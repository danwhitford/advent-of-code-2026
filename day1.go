package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"sort"
	"strconv"
)

type Day1 struct{}

func (d Day1) Part1(r io.Reader, w io.Writer) {
	ids := make(map[int]*int)
	bufin := bufio.NewScanner(r)
	for bufin.Scan() {
		id := bufin.Text()
		id_n, err := strconv.Atoi(id)
		if err != nil {
			log.Fatalf("%v", err)
		}
		val, prs := ids[id_n]
		if !prs {
			inital := 1
			ids[id_n] = &inital
		} else {
			*val += 1
		}
	}

	if bufin.Err() != nil {
		log.Fatalf("bufin got error %v", bufin.Err())
	}

	var id_keys []int
	for k := range ids {
		id_keys = append(id_keys, k)
	}
	sort.Slice(id_keys, func(i, j int) bool {
		return *ids[id_keys[i]] > *ids[id_keys[j]]
	})

	log.Printf("%+v\n", id_keys[:3])
	fmt.Fprintln(w, id_keys[0]*id_keys[1]*id_keys[2])
}

func (d Day1) Part2(r io.Reader, w io.Writer) {
	ids := make(map[int]*int)
	bufin := bufio.NewScanner(r)
	for bufin.Scan() {
		id := bufin.Text()
		id_n, err := strconv.Atoi(id)
		if err != nil {
			log.Fatalf("%v", err)
		}
		val, prs := ids[id_n]
		if !prs {
			inital := 1
			ids[id_n] = &inital
		} else {
			*val += 1
		}
	}

	if bufin.Err() != nil {
		log.Fatalf("bufin got error %v", bufin.Err())
	}

	var id_keys []int
	for k := range ids {
		id_keys = append(id_keys, k)
	}
	sort.Slice(id_keys, func(i, j int) bool {
		return *ids[id_keys[i]] < *ids[id_keys[j]]
	})

	log.Printf("%+v\n", id_keys[:3])
	fmt.Fprintln(w, id_keys[0]*id_keys[1]*id_keys[2])
}
