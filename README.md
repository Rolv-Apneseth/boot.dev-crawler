# Boot.dev: Crawler

Basic web crawler, written in Go as part of a [boot.dev](https://www.boot.dev) course

## Requirements

- [Go](https://go.dev/)

## Setup  

1. Clone the repo:

    ```sh
    git clone https://github.com/Rolv-Apneseth/boot.dev-crawler.git
    ```

2. Build the project:

    ```sh
    cd boot.dev-crawler
    go build -o crawler
    ```

3. Place in your `$PATH`, e.g.:

    ```sh
    cp crawler ~/.local/bin/
    ```

## Usage

****

```sh
# Default concurrency and max page limits (5 and 50 respectively)
crawler "https://google.com"
# Set limit to concurrency (number of fetches which can occur at once)
crawler "https://google.com" 2
# Set limit to concurrency and max pages (crawler exits after the max number of pages is crawled)
crawler "https://google.com" 2 15
```

## License  

[MIT](./LICENSE)
