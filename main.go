// Command gcdlcm prints the gcd and lcm of the integers given on the
// command line.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// report is the payload printed by the -json flag.
type report struct {
	Values []int64 `json:"values"`
	GCD    int64   `json:"gcd"`
	LCM    int64   `json:"lcm"`
}

// failure is the payload printed by the -json flag when an input is rejected.
type failure struct {
	Error string `json:"error"`
}

func main() {
	asJSON := flag.Bool("json", false, "emit a JSON report")
	quiet := flag.Bool("quiet", false, "print only the two numbers")
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "gcdlcm: provide at least one integer")
		os.Exit(2)
	}

	values, err := parseArgs(flag.Args())
	if err != nil {
		exitWithError(*asJSON, err)
	}

	lcm, err := lcmAll(values)
	if err != nil {
		exitWithError(*asJSON, err)
	}

	out := report{Values: values, GCD: gcdAll(values), LCM: lcm}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(os.Stderr, "gcdlcm: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if *quiet {
		fmt.Printf("%d %d\n", out.GCD, out.LCM)
		return
	}
	fmt.Printf("gcd=%d lcm=%d\n", out.GCD, out.LCM)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gcdlcm [-json] [-quiet] <int> [int ...]")
	fmt.Fprintln(os.Stderr, "computes the gcd and lcm of the given integers")
	flag.PrintDefaults()
}

func exitWithError(asJSON bool, err error) {
	if asJSON {
		_ = json.NewEncoder(os.Stdout).Encode(failure{Error: err.Error()})
	} else {
		fmt.Fprintf(os.Stderr, "gcdlcm: %v\n", err)
	}
	os.Exit(1)
}
