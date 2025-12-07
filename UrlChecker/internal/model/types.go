package model

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// API TYPES

type IncomingRequest struct {
	Urls []string `json:"links"`
	Ids  []int    `json:"links_list"`
}

type OutgoingCheckResponse struct {
	Urls map[string]string `json:"links"`
	Id   int               `json:"links_num"`
}

type RestartResponse struct {
	Id      int    `json:"links_num"`
	Message string `json:"message"`
}

// INTERNAL TYPES

type UrlAvaliabilityChunk struct {
	Id        int               `json:"id"`
	Urls      map[string]string `json:"urls"`
	TimeStamp time.Time         `json:"timestamp"`
}

func (c *UrlAvaliabilityChunk) Log() {
	bldr := &strings.Builder{}

	fmt.Fprintf(bldr, "Chunk #%d of %d urls checked at %s\n", c.Id, len(c.Urls), c.TimeStamp.Format("2006-01-02 15:04:05"))

	for url, status := range c.Urls {
		fmt.Fprintf(bldr, "%s: %s\n", url, status)
	}

	log.Print(bldr.String())
}
