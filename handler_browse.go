package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jlostaln/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 1 {
		return fmt.Errorf("usage: %s [limit]", cmd.Name)
	}
	if len(cmd.Args) == 1 {
		var err error
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("couldn't parse limit to type int: %v", err)
		}
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts for user: %w", err)
	}
	fmt.Printf("Found %d posts for user %s:\n", len(posts), user.Name)
	for _, post := range posts {
		fmt.Printf("* Title: %s\n", post.Title)
		fmt.Printf("* Description: %s\n", post.Description)
		fmt.Printf("* PublishedAt: %v\n", post.PublishedAt)
		fmt.Printf("* URL: %s\n", post.Url)
		fmt.Println(" === END OF POST ===")
	}
	fmt.Println("===================")

	return nil
}
