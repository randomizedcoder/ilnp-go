package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/randomizedcoder/ilnp-go/internal/ilnpwire"
)

// The controller supplies immutable byte boundaries, in r0..r3,rs order.
// A partial pcap record or unmatched barrier keeps the request pending.
func follow(dir string, size, initial int, input io.Reader, output io.Writer) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := root.ReadFile("scenario.json")
	if err != nil {
		return err
	}
	schedule, err := readScenario(data, size, initial)
	if err != nil {
		return err
	}
	proof, err := ilnpwire.NewChunkProof(size, initial, schedule.Ports)
	if err != nil {
		return err
	}
	var files [5]*os.File
	offset := [5]int64{24, 24, 24, 24, 24}
	for i, name := range []string{"r0", "r1", "r2", "r3", "rs"} {
		f, err := root.Open(name + ".pcap")
		if err != nil {
			return err
		}
		defer f.Close()
		files[i] = f
	}
	in, out := json.NewDecoder(input), json.NewEncoder(output)
	for {
		var request struct {
			Ends []int64
			Want []ilnpwire.Expectation
		}
		if err := in.Decode(&request); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if len(request.Ends) != len(files) {
			return fmt.Errorf("expected five capture ends")
		}
		var result ilnpwire.Checkpoint
		for i, end := range request.Ends {
			if end < offset[i] {
				return fmt.Errorf("capture %d shrank", i)
			}
			f := files[i]
			info, errStat := f.Stat()
			if errStat != nil {
				return errStat
			}
			if end > info.Size() {
				return fmt.Errorf("capture %d ends beyond file", i)
			}
			part := io.MultiReader(io.NewSectionReader(f, 0, 24), io.NewSectionReader(f, offset[i], end-offset[i]))
			if err = proof.Append(i, part); err != nil {
				// An exact cut after the record header returns EOF.
				// A cut within the header or frame returns UnexpectedEOF.
				if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
					break
				}
				return err
			}
			offset[i] = end
		}
		if err == nil {
			result, err = proof.Check(request.Want)
		}
		if err != nil {
			if err := out.Encode(map[string]string{"pending": err.Error()}); err != nil {
				return err
			}
		} else if err := out.Encode(result); err != nil {
			return err
		}
	}
}
