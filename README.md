# Steam Key Generator

A CLI app which generates random strings conforming to various Steam key formats.

## How to use

You need [Go](https://go.dev/) installed on your system. Run the CLI app by following these steps:

```sh
# Clone this repository
$ git clone https://github.com/TheWilley/Steam-Key-Generator

# Go into the repository
$ cd Steam-Key-Generator

# Build app
$ go build

# Run app
$ ./Steam-Key-Generator <flags>

# You can also run without building...
$ go run main.go <flags>

# or run tests
$ go test
```

Use the `-type` flag to specify one of these formats:
| Value | Length | Format | Example |
| :--- | :--- | :--- | :--- |
| standard | 15 chars | 3 sections | XXXXX-XXXXX-XXXXX |
| extended | 25 chars | 5 sections | XXXXX-XXXXX-XXXXX-XXXXX-XXXXX |
| special | 15 chars | 1 section | XXXXXXXXXXXXXXX |

Example: `./Steam-Key-Generator -type standard`

## License

[MIT](LICENSE)
