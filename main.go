package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: vstore <put|get|search|list> [flags]")
	}
	switch args[0] {
	case "put":
		return runPut(args[1:])
	case "get":
		return runGet(args[1:])
	case "search":
		return runSearch(args[1:])
	case "list":
		return runList(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func openStore(db string) (*Store, error) {
	s := NewStore(db)
	if err := s.Load(); err != nil {
		return nil, err
	}
	return s, nil
}

func runPut(args []string) error {
	fs := flag.NewFlagSet("put", flag.ContinueOnError)
	db := fs.String("db", "vectors.json", "path to the store file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return errors.New("put needs an id and a vector file")
	}
	data, err := os.ReadFile(fs.Arg(1))
	if err != nil {
		return err
	}
	vec, err := ParseVector(data)
	if err != nil {
		return err
	}
	s, err := openStore(*db)
	if err != nil {
		return err
	}
	if err := s.Put(fs.Arg(0), vec); err != nil {
		return err
	}
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Printf("stored %s (%d dims)\n", fs.Arg(0), len(vec))
	return nil
}

func runGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	db := fs.String("db", "vectors.json", "path to the store file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("get needs an id")
	}
	s, err := openStore(*db)
	if err != nil {
		return err
	}
	vec, err := s.Get(fs.Arg(0))
	if err != nil {
		return err
	}
	out, err := json.Marshal(vec)
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}

func runSearch(args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	db := fs.String("db", "vectors.json", "path to the store file")
	top := fs.Int("top", 5, "number of hits to return")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("search needs a query vector file")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	query, err := ParseVector(data)
	if err != nil {
		return err
	}
	s, err := openStore(*db)
	if err != nil {
		return err
	}
	hits, err := s.Search(query, *top)
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(hits, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	db := fs.String("db", "vectors.json", "path to the store file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	s, err := openStore(*db)
	if err != nil {
		return err
	}
	for _, id := range s.IDs() {
		fmt.Println(id)
	}
	return nil
}
