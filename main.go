package main

import (
	"bullion/logic"
	"bullion/tools/filter"
	"flag"
	"fmt"
	"os"
)

func main() {
	dirPtr := flag.String("d", "", "directory path")
	startPtr := flag.String("s", "", "start time (RFC3339)")
	endPtr := flag.String("e", "", "end time (RFC3339)")
	flag.Parse()

	if *dirPtr == "" || *startPtr == "" || *endPtr == "" {
		fmt.Println("unable to filter the data: missing required arguments (-d, -s, -e)")
		os.Exit(1)
	}

	_, err := filter.ValidationDirectory(*dirPtr)
	if err != nil {
		fmt.Printf("unable to filter the data: %v\n", err)
		os.Exit(1)
	}

	start, err := filter.ParseTime(*startPtr)
	if err != nil {
		fmt.Printf("unable to filter the data: invalid start time format: %v\n", err)
		os.Exit(1)
	}

	end, err := filter.ParseTime(*endPtr)
	if err != nil {
		fmt.Printf("unable to filter the data: invalid end time format: %v\n", err)
		os.Exit(1)
	}

	_, err = filter.ValidationDate(start, end)
	if err != nil {
		fmt.Printf("unable to filter the data:  %v\n", err)
		os.Exit(1)
	}

	// Logic in here for process.
	check, err := logic.ProsesFilterCSV("results", *dirPtr, start, end)
	if !check {
		if err != nil {
			fmt.Printf("unable to filter the data:  %v\n", err)
			os.Exit(1)
		}
	}
	fmt.Println("successfully filter the data")
}
