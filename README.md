# Asset Inspector

```text
   _____                        __    .__                                     __                
  /  _  \   ______ ______ _____/  |_  |__| ____   ____________   ____   _____/  |_  ___________ 
 /  /_\  \ /  ___//  ___// __ \   __\ |  |/    \ /  ___/\____ \_/ __ \_/ ___\   __\/  _ \_  __ \
/    |    \\___ \ \___ \\  ___/|  |   |  |   |  \\___ \ |  |_> >  ___/\  \___|  | (  <_> )  | \/
\____|__  /____  >____  >\___  >__|   |__|___|  /____  >|   __/ \___  >\___  >__|  \____/|__|   
        \/     \/     \/     \/               \/     \/ |__|        \/     \/                   
                                                                                                                
```

A small command-line utility written in Go that inspects a file's basic metadata and previews its contents safely.

Asset Inspector is also a hands-on Go system-programming project. It demonstrates file handling, buffered I/O, byte inspection, and input-size limits.

## Features

- Reads a file path provided as a command-line argument.
- Displays the file name and size using file metadata.
- Uses a **4 KiB buffered reader** for file input.
- Enforces a maximum file size of **1 MiB**.
- Shows the total number of bytes read.
- Displays up to the first **32 bytes** in hexadecimal format.
- Displays a quoted text preview of those same bytes.
- Returns readable errors when a file cannot be opened, inspected, or read.

## How it works

```text
       File path
           |
           v
   Open the requested file
           |
           v
    Read file metadata
           |
           v
   Check the 1 MiB limit
           |
           v
  Read through a 4 KiB buffer
           |
           v
   Count the bytes read
           |
           v
 Show first 32 bytes as HEX
           |
           v
   Show text preview
```

## Requirements

- Go **1.27.3** or a compatible Go toolchain that supports the version declared in `go.mod`.
- Git.

## Installation

Clone the repository and enter the project directory:

```bash
git clone https://github.com/MrEchoFi/Asset_inspector.git
cd Asset_inspector
```

Download or tidy the module dependencies:

```bash
go mod tidy
```

The current implementation uses Go standard-library packages, so it does not require third-party dependencies.

## Usage

Run the program with a file path:

```bash
go run . <file-path>
```

For example, create a sample file:

```bash
echo "Hello from N2O Engine!" > sample.n2o
```

Inspect it:

```bash
go run . sample.n2o
```

The program prints the file name, file size, number of bytes read, a hexadecimal preview, and a quoted text preview. Because `echo` normally appends a newline, the sample file contains 23 bytes.

### Build an executable

Build the program:

```bash
go build -o asset_inspector .
```

Run the executable:

```bash
./asset_inspector sample.n2o
```

You can also install the command into your Go binary directory:

```bash
go install .
```

Then run it by command name, provided your Go binary directory is on `PATH`:

```bash
asset_inspector sample.n2o
```

## File size limit

Asset Inspector currently accepts files up to **1 MiB**. Files larger than that are rejected before the program reads their contents. The read operation also uses `io.LimitReader` as an additional safeguard.

The 4 KiB value is the size of the buffered reader, not the maximum file size. The program can read a file larger than 4 KiB, up to its 1 MiB limit.

## Project structure

```text
Asset_inspector/
├── go.mod
├── main.go
└── README.md
```

## Go concepts demonstrated

| Package / concept | Purpose |
|---|---|
| `os` | Opening files, reading metadata, and handling command-line arguments |
| `bufio` | Buffered file reading |
| `io` | Reading data and limiting the amount read |
| `fmt` | Formatting output and wrapping errors |
| `defer` | Ensuring the opened file is closed |
| `[]byte` | Working with raw file bytes |

## Current scope and limitations

This is a lightweight file-inspection utility, not a full file-format analyzer. The current version:

- does not recursively inspect directories;
- does not identify or parse file formats;
- does not modify files;
- does not display the complete contents of a file;
- does not read files larger than 1 MiB.

The text preview is a quoted representation of the first bytes. It is not a guarantee that the file contains valid UTF-8 text.

## Possible future improvements

These are ideas for future versions, not features currently implemented:

- Add command-line flags for configurable limits and preview lengths.
- Add recursive directory inspection.
- Add file-type detection using file signatures (magic bytes).
- Add JSON output for scripting and automation.
- Add unit tests and benchmarks.
- Add clearer help and version commands.

## Contributing

Contributions, suggestions, and bug reports are welcome.

1. Fork the repository.
2. Create a feature branch:

   ```bash
   git checkout -b feature/your-change
   ```

3. Make a focused change and add tests where appropriate.
4. Format the code and run the tests:

   ```bash
   gofmt -w .
   go test ./...
   ```

5. Open a pull request with a clear explanation of the change.

Please keep changes aligned with the project's current scope and update this README when behavior or command usage changes.

## Author

**MrEchoFi** — [GitHub](https://github.com/MrEchoFi)

Repository: <https://github.com/MrEchoFi/Asset_inspector>

## License

No license file was present in the repository when this README was prepared. Until a license is added, do not assume that the code is available for reuse, redistribution, or modification under an open-source license. Add a `LICENSE` file to communicate the project's intended terms.
