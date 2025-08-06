package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestHello(tester *testing.T) {
	// Capture the console output
	originalStandardOutput := os.Stdout
	pipeReader, pipeWriter, pipeError := os.Pipe()
	if pipeError != nil {
		tester.Fatalf("Failed to create pipe : %v", pipeError)
	}

	// Redirect std output to the pipe writer
	os.Stdout = pipeWriter

	// Execute
	helloWorld()

	// Close the pipe to finalize the output
	closePipeWriterError := pipeWriter.Close()
	if closePipeWriterError != nil {
		tester.Fatalf("Failed to close the pipe writer: %v", closePipeWriterError)
	}

	// Restore the orginal std output
	os.Stdout = originalStandardOutput

	// Read the captured output from the pipe
	var capturedOutputBuffer bytes.Buffer
	numberOfBytesRead, readFromPipeError := capturedOutputBuffer.ReadFrom(pipeReader)
	if readFromPipeError != nil {
		tester.Fatalf("Failed to read from the pipe reader: %v", readFromPipeError)
	}
	fmt.Printf("number of bytes read: %v \n", numberOfBytesRead)

	// Assert
	actualOutput := capturedOutputBuffer.String()
	expectedOutput := "Hello World!\n"

	if actualOutput != expectedOutput {
		tester.Errorf("Test failed with unexpected output.\nExpected: %q\nActual: %q", expectedOutput, actualOutput)
	}
}
