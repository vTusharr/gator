# Gator

Gator is a cli rss feed aggregator built in Go. It allows you to add feeds, fetch posts on a timer, follow different feeds as different users, and browse the latest posts directly from your terminal!

## prerequisites
- **Go** 
- **PostgreSQL**

## Installation

You can install the `gator` CLI directly onto your system using `go install`:

```bash
go install github.com/vtusharr/gator@latest
```
*( you can also clone this repository and run `go install .` from the root directory).*

If  prefer a faster binary footprint, you can compile the project using the included `makefile`(currently for amd_v3 ,change acc. to your micro-arch):
```bash
make build
```
This generates an optimized binary in your current directory.

## config
Gator requires a configuration file to know how to connect to your postgres database. 

Create a file in your home directory named `.gatorconfig.json`:
```bash
touch ~/.gatorconfig.json
```
And add the following JSON (replace the URL with your actual local Postgres connection string):
```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

## Usage & Basic Commands

Once configured, here are a few fundamental commands to get you started:

- **Register a new user:**
  ```bash
  gator register <your_name>
  ```
- **Login as an existing user:**
  ```bash
  gator login <your_name>
  ```
- **Add & follow a new RSS feed:**
  ```bash
  gator addfeed "TechCrunch" "https://techcrunch.com/feed/"
  ```
- **Start the aggregator (fetches new posts continuously at a set interval):**
  ```bash
  gator agg 1m
  ```
- **Browse the latest posts from your followed feeds:**
  ```bash
  gator browse 5
  ```
