package main

import (
	"fmt"
	"maps"
	"strings"
)

/*A map maps keys to values.
The zero value of a map is nil. A nil map has no keys, nor can keys be added.
The make function returns a map of the given type, initialized and ready for use. */

type Vertexs struct {
	Lat, Long float64
}

// Map literals are like struct literals, but keys are required.
var m = map[string]Vertexs{
	"Bell Labs": Vertexs{
		40.68433, -74.39967,
	},
	"Google": Vertexs{
		37.42202, -122.08408,
	},
}

/*Implement WordCount. It should return a map of the counts of each “word” in the string s. The wc.Test function runs a test suite against the provided function and prints success or failure. */
func WordCount(s string) map[string]int {
	wc := make(map[string]int, 0)
	strArr := strings.Fields(s)
	for i := range strArr {
		wc[strArr[i]] = wc[strArr[i]] + 1
	}
	return wc
}

func mapsDemo() {
	fmt.Println(m)
}

func IsAnagram(s string, t string) bool {
	mapOfS := make(map[string]int, 0)
	mapOfT := make(map[string]int, 0)
	sArr := strings.Fields(s)
	tArr := strings.Fields(t)
	for i := range sArr {
		mapOfS[sArr[i]] = mapOfS[sArr[i]] + 1
	}
	for i := range tArr {
		mapOfT[tArr[i]] = mapOfT[tArr[i]] + 1
	}
	//till here, both maps of word count has been made.
	return maps.Equal(mapOfS, mapOfT)
}

func IsAnagram2(s string, t string) bool {

	if len(s) != len(t) {
		return false
	}

	mapOfS := make(map[rune]int, 0)
	mapOfT := make(map[rune]int, 0)

	//Iterate over the strings and build maps
	for _, ch := range s {
		mapOfS[ch] = mapOfS[ch] + 1
	}

	for _, ch := range t {
		mapOfT[ch] = mapOfT[ch] + 1
	}

	//Iterate over maps to check if they are equal or not
	for k, v := range mapOfS {
		if mapOfT[k] != v {
			return false
		}
	}

	return true
}
