// Command content is the offline content pipeline (TDD §5.2):
//
//	content fetch [--pin]   download the pinned corpora into .corpus-cache/
//	content import          verify checksums, count lemmas, write content/corpus/
//	content build           compile content/authoring + content/corpus into content/bundle/
//	content validate        validate the compiled bundle; --release also enforces the editorial gate
//	content pools TENSE     propose the verses that fill the passage pools of one tense (--out FILE)
//	content preview LESSON  print the session a learner would get, with its answer key
//
// Only `fetch` touches the network. The server never runs any of this.
package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	lockPath    = "content/sources.lock.json"
	cacheDir    = ".corpus-cache"
	corpusDir   = "content/corpus"
	authorDir   = "content/authoring"
	bundleDir   = "content/bundle"
	lexiconPath = authorDir + "/lexicon.json"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	var err error
	switch cmd {
	case "fetch":
		pin := fs.Bool("pin", false, "record checksums for lock entries that have none (adopting a new revision)")
		_ = fs.Parse(args)
		err = runFetch(*pin)
	case "import":
		_ = fs.Parse(args)
		err = runImport()
	case "build":
		_ = fs.Parse(args)
		err = runBuild()
	case "validate":
		release := fs.Bool("release", false, "also enforce the editorial review gate required for a production release")
		report := fs.String("report", "", "write the machine-readable validation report to this path")
		_ = fs.Parse(args)
		err = runValidate(*release, *report)
	case "pools":
		out := fs.String("out", "", "write the worksheet of proposed verses to this path")
		_ = fs.Parse(args)
		if fs.NArg() != 1 {
			usage()
		}
		err = runPools(fs.Arg(0), *out)
	case "preview":
		seed := fs.Int64("seed", 1, "session seed")
		_ = fs.Parse(args)
		if fs.NArg() != 1 {
			usage()
		}
		err = runPreview(fs.Arg(0), *seed)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "content "+cmd+":", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: content fetch [--pin] | import | build | validate [--release] [--report FILE] | pools [--out FILE] TENSE | preview [--seed N] LESSON")
	os.Exit(2)
}

func logf(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }
