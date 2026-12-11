package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// sample is one JSON value to check, with where it came from.
type sample struct {
	File string
	Line int
	Data []byte
}

// readSamples reads every file and directory in args. A .jsonl or .ndjson
// file holds one value per line; any other file holds exactly one value.
// It returns an error for anything it can't trust, and the caller refuses
// the whole run.
func readSamples(args []string, stdin io.Reader) ([]sample, int, error) {
	var files []string
	for _, a := range args {
		if a == "-" {
			files = append(files, a)
			continue
		}
		st, err := os.Stat(a)
		if err != nil {
			return nil, 0, err
		}
		if !st.IsDir() {
			files = append(files, a)
			continue
		}
		var found []string
		err = filepath.WalkDir(a, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p != a && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			switch strings.ToLower(filepath.Ext(p)) {
			case ".json", ".jsonl", ".ndjson":
				found = append(found, p)
			}
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		if len(found) == 0 {
			return nil, 0, fmt.Errorf("%s: directory has no .json, .jsonl or .ndjson files", a)
		}
		sort.Strings(found)
		files = append(files, found...)
	}
	if len(files) == 0 {
		return nil, 0, fmt.Errorf("no sample files given")
	}
	var out []sample
	for _, f := range files {
		var data []byte
		var err error
		name := f
		if f == "-" {
			name = "stdin"
			data, err = io.ReadAll(stdin)
		} else {
			data, err = os.ReadFile(f)
		}
		if err != nil {
			return nil, 0, err
		}
		got, err := splitFile(name, data)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, got...)
	}
	return out, len(files), nil
}

func isLines(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jsonl", ".ndjson":
		return true
	}
	return false
}

func splitFile(name string, data []byte) ([]sample, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%s: file is empty", name)
	}
	if !isLines(name) {
		if !json.Valid(data) {
			return nil, fmt.Errorf("%s: %s", name, invalidReason(data))
		}
		return []sample{{File: name, Data: data}}, nil
	}
	if data[len(data)-1] != '\n' {
		return nil, fmt.Errorf("%s: the last line has no line break, so the file may have been cut off while it was written", name)
	}
	var out []sample
	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if !json.Valid(line) {
			return nil, fmt.Errorf("%s:%d: %s", name, i+1, invalidReason(line))
		}
		out = append(out, sample{File: name, Line: i + 1, Data: line})
	}
	return out, nil
}

// invalidReason says why data isn't one JSON value, and names the usual
// culprits: a log or error message saved in place of the payload, a cut-off
// file, or several values in a file that isn't .jsonl.
func invalidReason(data []byte) string {
	var v any
	err := json.Unmarshal(data, &v)
	msg := "not valid JSON"
	if err != nil {
		msg += " (" + err.Error() + ")"
	}
	t := bytes.TrimSpace(data)
	switch {
	case bytes.HasPrefix(t, []byte("\xef\xbb\xbf")):
		msg += "; it starts with a UTF-8 byte order mark, which encoding/json rejects too: remove the first three bytes"
	case t[0] != '{' && t[0] != '[' && t[0] != '"' && !bytes.HasPrefix(t, []byte("true")) &&
		!bytes.HasPrefix(t, []byte("false")) && !bytes.HasPrefix(t, []byte("null")) && !(t[0] == '-' || t[0] >= '0' && t[0] <= '9'):
		msg += "; it starts with " + quoteStart(t) + ", which looks like command output, a log or an error page, not a payload"
	case err != nil && strings.Contains(err.Error(), "unexpected end of JSON input"):
		msg += "; it ends before the JSON value does, so it looks cut off"
	case err != nil && strings.Contains(err.Error(), "after top-level value"):
		msg += "; it holds more than one value: name the file .jsonl if it has one value per line"
	}
	return msg
}

func quoteStart(t []byte) string {
	s := string(t)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 60 {
		s = s[:60] + " ..."
	}
	return fmt.Sprintf("%q", s)
}
