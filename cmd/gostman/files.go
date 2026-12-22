package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kunalgoesbyken/gostman/engine"
)

type fileAccess struct {
	allowed bool
}

func (f *fileAccess) register(flags *flag.FlagSet) {
	flags.BoolVar(&f.allowed, "allow-files", false, "")
}

func (f fileAccess) beside(source string) engine.FileReader {
	if !f.allowed {
		return nil
	}
	root, err := filepath.Abs(source)
	if err != nil {
		root = source
	}
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		root = filepath.Dir(root)
	}
	return engine.FolderFiles(root)
}

// reportOutput sends a command's report to standard output, or to a file when
// --output names one. A file keeps only the report; finish prints the one line
// that says where it went.
type reportOutput struct {
	writer io.Writer
	stdout io.Writer
	path   string
	file   *os.File
}

func openReportOutput(path string, stdout io.Writer) (*reportOutput, error) {
	out := &reportOutput{stdout: stdout, path: path}
	if path == "" {
		out.writer = stdout
		return out, nil
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	out.file = file
	out.writer = file
	return out, nil
}

func (o *reportOutput) finish() error {
	if o.file == nil {
		return nil
	}
	err := o.file.Close()
	o.file = nil
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(o.stdout, "Wrote %s.\n", o.path)
	return err
}

func (o *reportOutput) abandon() {
	if o.file != nil {
		o.file.Close()
		o.file = nil
	}
}
