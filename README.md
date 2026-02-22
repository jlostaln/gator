# Gator - RSS Feed Aggregator CLI

Gator is a command-line RSS feed aggregator that allows you to follow your favorite feeds and browse posts directly in your terminal.

## Prerequisites

Before running Gator, you'll need to have the following installed:

- **Go** (1.25 or later) - [Download Go](https://go.dev/dl/)
- **PostgreSQL** - [Download PostgreSQL](https://www.postgresql.org/download/)

Make sure PostgreSQL is running and you have created a database for Gator to use.

## Installation

Install the Gator CLI using Go:

```bash
go install github.com/jlostaln/gator@latest
```

## Configuration

Gator requires a configuration file located at `~/.gatorconfig.json`. Create this file with the following structure:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```
Replace username, password, and gator (database name) with your PostgreSQL credentials.

## Usage
### Register a new user

```bash
gator register <username>
```

### Login as an existing user
```bash
gator login <username>
```

### Add a new feed
```bash
gator addfeed <feed_name> <feed_url>
```

### List all feeds
```bash
gator feeds
```

### Follow a feed
```bash
gator follow <feed_url>
```

### View feeds you're following
```bash
gator following
```

### Start the aggregator
Continuously fetches new posts from feeds at the specified interval:

```bash
gator agg <time_between_requests>
```

Example: `gator agg 1m` fetches every minute.

### Browse posts
View recent posts from feeds you follow:
```bash
gator browse [limit]
```

The limit is optional and defaults to 2 posts.
