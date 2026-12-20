package main

// built a tool which can read a file data under 4096 or 4kb buffer and it will read the file matadata .
// The tool will find or calculate total bytes of the file, the tool will show first 32 bytes of the file as hex bytes.
// The tool will read maximum 1 MiB data -> for this condition you can take a logic as first find the file size[metadata]and then
// take a if condition.

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

const (
	MaxFileData int64 = 1 << 20 //1 MiB
	bufferSize        = 4096
)

func asset_inspector(path string) error {

	open_file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("Could not open the file: %w", err)
	}
	defer open_file.Close()

	read_metadata, err := open_file.Stat()
	if err != nil {
		return fmt.Errorf("Can not read the file metadata: %w", err)
	}

	ascii:= `   _____                        __    .__                                     __                
  /  _  \   ______ ______ _____/  |_  |__| ____   ____________   ____   _____/  |_  ___________ 
 /  /_\  \ /  ___//  ___// __ \   __\ |  |/    \ /  ___/\____ \_/ __ \_/ ___\   __\/  _ \_  __ \
/    |    \\___ \ \___ \\  ___/|  |   |  |   |  \\___ \ |  |_> >  ___/\  \___|  | (  <_> )  | \/
\____|__  /____  >____  >\___  >__|   |__|___|  /____  >|   __/ \___  >\___  >__|  \____/|__|   
        \/     \/     \/     \/               \/     \/ |__|        \/     \/                   
                                                                                                `
	
	fmt.Println(ascii)
	fmt.Println("=== File Info ===")
	fmt.Println("File name: ", read_metadata.Name())
	fmt.Println("File size: ", read_metadata.Size(), "bytes")

	if read_metadata.Size() > MaxFileData {
		return fmt.Errorf("file exceeds 1 MiB safety limit")
	}

	reader_size := bufio.NewReaderSize(open_file, bufferSize)

	read_file, err := io.ReadAll(io.LimitReader(reader_size, MaxFileData+1))
	if err != nil {
		return fmt.Errorf("Couldn't read the file %w", err)
	}
	if int64(len(read_file)) > MaxFileData {
		return fmt.Errorf("file exceeded the read limit")
	}

	fmt.Println("Length of data in the file: \n", len(read_file))

	limit := len(read_file)

	if limit > 32 {
		limit = 32
	}

	fmt.Printf("=== First 32 Bytes of the file as HEX: % X ===\n", read_file[:limit])
	fmt.Println("\n=== Text Preview ===")
   fmt.Printf("%q\n", read_file[:limit])
	fmt.Println("Author: @github.com/MrEchoFi")

	return nil
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: asset_inspector <file path>")
		os.Exit(2)
	}

	if err := asset_inspector(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
