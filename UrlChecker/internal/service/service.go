package service

import (
	"log"
	"net/http"
	"strings"
	"time"

	"UrlChecker/internal/config"
	model "UrlChecker/internal/model"
)

type Service struct {
	client *http.Client
}

func NewService() *Service {
	return &Service{
		client: &http.Client{
			Timeout: config.TIMEOUT,
		},
	}
}

func (s *Service) checkUrl(url string, ch *chan *[]string) {
	result := make([]string, 2)
	result[0] = url
	result[1] = config.STATUS_NOT_CHECKED

	targetUrl := url
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		targetUrl = "https://" + url
	}

	resp, err := s.client.Head(targetUrl)
	if err != nil || resp.StatusCode >= 400 {
		result[1] = config.STATUS_DOWN
	} else {
		result[1] = config.STATUS_UP
	}

	if err != nil {
		log.Printf("Error checking url %s: %v", url, err)
	} else {
		log.Printf("URL %s: %s", url, resp.Status)
	}

	*ch <- &result
}

func (s *Service) CheckChunk(chunk *model.UrlAvaliabilityChunk) {
	ch := make(chan *[]string, len(chunk.Urls))
	startTime := time.Now()

	for url := range chunk.Urls {
		go s.checkUrl(url, &ch)
	}

	for i := 0; i < len(chunk.Urls); i++ {
		resp := <-ch
		chunk.Urls[(*resp)[0]] = (*resp)[1]
	}

	chunk.TimeStamp = time.Now()

	log.Printf("Chunk #%d of %d urls checked in %s", chunk.Id, len(chunk.Urls), time.Since(startTime))
}
