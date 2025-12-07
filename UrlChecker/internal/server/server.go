package server

import (
	"UrlChecker/internal/model"
	"UrlChecker/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	_ "UrlChecker/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

type server struct {
	httpServer    *http.Server
	httpServerMux *http.ServeMux
	service       *service.Service
	dbms          *dbms
	mu            *sync.Mutex
}

func NewServer(ctx context.Context, cancel context.CancelFunc) *server {
	mux := http.NewServeMux()
	return &server{
		httpServer: &http.Server{
			Addr:    ":8080",
			Handler: mux,
		},
		httpServerMux: mux,
		service:       service.NewService(),
		dbms:          NewDBMS(ctx, cancel),
		mu:            new(sync.Mutex),
	}
}

func (s *server) Start() {
	err := s.dbms.start(s.service)
	if err != nil {
		log.Fatalf("Error starting dbms: %v", err)
	}

	s.httpServerMux.HandleFunc("/", s.request)
	s.httpServerMux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	log.Printf("Server is listening on port 8080")
	s.httpServer.ListenAndServe()
}

func (s *server) Stop() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(shutdownCtx)
}

// @Summary      Process URL checks or request reports
// @Description  Accepts a POST request with either a list of URLs to check, or a list of task IDs to generate a PDF report.
// @Tags         URLChecker
// @Accept       json
// @Produce      json
// @Produce      application/pdf
// @Param        request body model.IncomingRequest true "To check urls use field 'links_list'. To get the report use 'links_num'."
// @Success      200  {object}  model.OutgoingCheckResponse "Success response when checking URLs"
// @Success      200  {file}    string "Success response when getting a PDF report"
// @Failure      400  {string}  string "Invalid JSON or Invalid request"
// @Failure      405  {string}  string "Use POST method"
// @Failure      503  {object}  model.RestartResponse "Server is restarting. Please use sent links_num value to check the status of the chunk later."
// @Router       / [post]
func (s *server) request(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST method", http.StatusMethodNotAllowed)
		return
	}

	var req model.IncomingRequest
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if len(req.Urls) != 0 {
		chunk := s.dbms.newChunk(req)
		log.Printf("Chunk #%d created", chunk.Id)

		done := make(chan struct{})

		go func() {
			s.service.CheckChunk(&chunk)
			s.dbms.updateChunk(chunk)
			close(done)
		}()

		select {
		case <-done:
			response := model.OutgoingCheckResponse{
				Id:   chunk.Id,
				Urls: chunk.Urls,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
			log.Printf("Chunk #%d sent", chunk.Id)

		case <-s.dbms.ctx.Done():
			log.Printf("Shutdown initiated. Chunk #%d is not checked", chunk.Id)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)

			resp := model.RestartResponse{
				Id:      chunk.Id,
				Message: "Server is restarting. Please use sent links_num value to check the status of the chunk later.",
			}
			json.NewEncoder(w).Encode(resp)
		}

	} else if len(req.Ids) != 0 {
		chunks := make([]model.UrlAvaliabilityChunk, 0, len(req.Ids))
		for _, id := range req.Ids {
			if _, ok := s.dbms.chunks[id]; !ok {
				chunks = append(chunks, model.UrlAvaliabilityChunk{
					Id:   id,
					Urls: make(map[string]string, 0),
				})
			} else {
				chunks = append(chunks, s.dbms.chunks[id])
			}
		}

		pdf := service.GeneratePDF(chunks)
		if pdf == nil {
			http.Error(w, "Error generating PDF", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
		w.Header().Set("Content-Length", fmt.Sprint(len(pdf)))

		w.Write(pdf)

	} else {
		http.Error(w, "Invalid request. No links or link_nums", http.StatusBadRequest)
	}
}
