package server

import (
	"UrlChecker/internal/config"
	"UrlChecker/internal/model"
	"UrlChecker/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
)

type dbms struct {
	ctx    context.Context
	cancel context.CancelFunc

	chunks      map[int]model.UrlAvaliabilityChunk
	chunksCount int

	mu *sync.Mutex

	newChunkChan  chan model.UrlAvaliabilityChunk
	chunkDoneChan chan model.UrlAvaliabilityChunk
}

func NewDBMS(ctx context.Context, cancel context.CancelFunc) *dbms {
	return &dbms{
		ctx:    ctx,
		cancel: cancel,

		chunks:      make(map[int]model.UrlAvaliabilityChunk, 0),
		chunksCount: 0,

		mu: new(sync.Mutex),

		newChunkChan:  make(chan model.UrlAvaliabilityChunk),
		chunkDoneChan: make(chan model.UrlAvaliabilityChunk),
	}
}

func (dbms *dbms) start(service *service.Service) error {
	filenames, err := filepath.Glob(fmt.Sprintf("%s*%s", config.DB_PREFFIX, config.DB_SUFFIX))
	if err != nil {
		dbms.cancel()
		return fmt.Errorf("error listing files on dbms start: %v", err)
	}

	maxCount := 0

	log.Printf("Loading %d chunks from the disk...", len(filenames))
	for _, filename := range filenames {
		file, err := os.Open(filename)
		if err != nil {
			dbms.cancel()
			return fmt.Errorf("error opening file %s on dbms start: %v", filename, err)
		}
		defer file.Close()

		chunk := model.UrlAvaliabilityChunk{}
		if err := json.NewDecoder(file).Decode(&chunk); err != nil {
			dbms.cancel()
			return fmt.Errorf("error decoding file %s on dbms start: %v", filename, err)
		}

		if len(chunk.Urls) != 0 {
			for _, status := range chunk.Urls {
				if status == config.STATUS_NOT_CHECKED {
					service.CheckChunk(&chunk)
					err := saveChunkFile(chunk, dbms.cancel)
					if err != nil {
						dbms.cancel()
						return err
					}
				}
			}
		}

		dbms.chunks[chunk.Id] = chunk
		if chunk.Id > maxCount {
			maxCount = chunk.Id
		}
	}

	dbms.chunksCount = maxCount

	log.Printf("DB has been restored from the disk with %d (of %d) chunks", len(dbms.chunks), dbms.chunksCount)

	go dbms.newChunkWorker()
	go dbms.updateChunkWorker()

	log.Printf("DBMS started")
	return nil
}

// Returns a copy of the created chunk
func (dbms *dbms) newChunk(request model.IncomingRequest) model.UrlAvaliabilityChunk {
	chunk := model.UrlAvaliabilityChunk{Urls: make(map[string]string, len(request.Urls))}
	for _, url := range request.Urls {
		chunk.Urls[url] = config.STATUS_NOT_CHECKED
	}

	dbms.mu.Lock()
	defer dbms.mu.Unlock()

	dbms.chunksCount++
	chunk.Id = dbms.chunksCount

	dbms.newChunkChan <- chunk

	return chunk
}

func (dbms *dbms) newChunkWorker() {
	log.Printf("New chunk worker started")

	for {
		select {
		case chunk := <-dbms.newChunkChan:
			dbms.chunks[chunk.Id] = chunk
			err := saveChunkFile(chunk, dbms.cancel)
			if err != nil {
				log.Printf("Error saving chunk %d: %v", chunk.Id, err)
			}

		case <-dbms.ctx.Done():
			return
		}
	}
}

func (dbms *dbms) updateChunk(chunk model.UrlAvaliabilityChunk) {
	dbms.mu.Lock()
	defer dbms.mu.Unlock()

	dbms.chunkDoneChan <- chunk
}

func (dbms *dbms) updateChunkWorker() {
	log.Printf("Update chunk worker started")

	for {
		select {
		case chunk := <-dbms.chunkDoneChan:
			dbms.chunks[chunk.Id] = chunk
			err := saveChunkFile(chunk, dbms.cancel)
			if err != nil {
				log.Printf("Error saving chunk %d: %v", chunk.Id, err)
			}

		case <-dbms.ctx.Done():
			return
		}
	}
}

func saveChunkFile(chunk model.UrlAvaliabilityChunk, cancel context.CancelFunc) error {
	file, err := os.Create(fmt.Sprintf("%s%d%s", config.DB_PREFFIX, chunk.Id, config.DB_SUFFIX))
	if err != nil {
		cancel()
		return fmt.Errorf("error creating file %s%d%s: %v", config.DB_PREFFIX, chunk.Id, config.DB_SUFFIX, err)
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(chunk); err != nil {
		cancel()
		return fmt.Errorf("error encoding file %s%d%s: %v", config.DB_PREFFIX, chunk.Id, config.DB_SUFFIX, err)
	}

	return nil
}
