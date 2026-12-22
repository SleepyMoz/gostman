package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/kunalgoesbyken/gostman/loader"
	"github.com/kunalgoesbyken/gostman/runner"
)

func listCommand(arguments []string, stdout, stderr *os.File) int {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	folder := flags.String("folder", "", "")
	asJSON := flags.Bool("json", false, "")
	positional, err := parseInterspersed(flags, arguments)
	if err == nil && len(positional) > 1 {
		err = errors.New("name at most one export file or workspace folder to list")
	}
	if err != nil {
		return misuse(stderr, err.Error())
	}
	path := currentFolder
	if len(positional) == 1 {
		path = positional[0]
	}
	stored, err := loader.Load(path)
	if err != nil {
		return complain(stderr, err)
	}
	session, err := runner.NewSession(runner.Options{}.Policy())
	if err != nil {
		return complain(stderr, err)
	}
	listed, err := session.Catalog(stored, *folder)
	if err != nil {
		return complain(stderr, err)
	}
	if *asJSON {
		if err := writeJSON(stdout, listedRequests(listed)); err != nil {
			return complain(stderr, err)
		}
		return exitPassed
	}
	printRequests(stdout, listed)
	return exitPassed
}

type listedRequest struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Folder string   `json:"folder"`
	Method string   `json:"method"`
	URL    string   `json:"url"`
	Tags   []string `json:"tags"`
}

func listedRequests(listed []runner.Listed) []listedRequest {
	output := make([]listedRequest, 0, len(listed))
	for _, candidate := range listed {
		tags := candidate.Request.Tags
		if tags == nil {
			tags = []string{}
		}
		output = append(output, listedRequest{
			ID:     candidate.Request.ID,
			Name:   candidate.Request.Name,
			Folder: candidate.Folder,
			Method: candidate.Request.Method,
			URL:    candidate.Request.URL,
			Tags:   tags,
		})
	}
	return output
}

func printRequests(stdout io.Writer, listed []runner.Listed) {
	if len(listed) == 0 {
		fmt.Fprintln(stdout, "This collection has no requests.")
		return
	}
	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	for _, candidate := range listed {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", candidate.QualifiedName(), candidate.Request.Method, candidate.Request.URL, candidate.Request.ID)
	}
	table.Flush()
}
