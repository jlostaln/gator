package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jlostaln/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <time_between_req>", cmd.Name)
	}

	timeBetweenReq, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("couldn't parse input time: %w", err)
	}
	fmt.Printf("Collecing feeds every %s\n", timeBetweenReq)

	ticker := time.NewTicker(timeBetweenReq)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	ctx := context.Background()
	nextFeed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Println("couldn't fetch next feeds", err)
		return
	}
	log.Printf("Fetching feed: %s (%s)\n", nextFeed.Name, nextFeed.Url)

	_, err = s.db.MarkFeedFetched(ctx, nextFeed.ID)
	if err != nil {
		log.Printf("couldn't mark feed %s fetched: %v", nextFeed.Name, err)
		return
	}
	rssFeed, err := fetchFeed(ctx, nextFeed.Url)
	if err != nil {
		log.Printf("couldn't fetch rss feed %s: %v", nextFeed.Name, err)
		return
	}
	for _, item := range rssFeed.Channel.Item {
		pubDate := dateLayout(item.PubDate)
		_, err := s.db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: pubDate,
			FeedID:      nextFeed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
		}
	}
	log.Printf("Feed %s collected, %v posts found", nextFeed.Name, len(rssFeed.Channel.Item))
	fmt.Println("===================")
}

func dateLayout(dateString string) time.Time {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC3339Nano,
	}

	var publishedAt time.Time
	var err error
	for _, layout := range layouts {
		publishedAt, err = time.Parse(layout, dateString)
		if err == nil {
			break
		}
	}
	if err != nil {
		publishedAt = time.Now().UTC()
		log.Printf("publishedAt was set to default Now(): %v", err)
	}
	return publishedAt
}
