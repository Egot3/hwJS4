package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Country struct {
	Name string
	tld //for list
	cca2 string
	ccn3 string
	cca3 string
	cioc string
    independent bool
    status string
    unMember bool
    unRegionalGroup string
	currencies {}
    idd {}
    capital []
    altSpellings []
    region string
    subregion string
    languages {}
    translations {}
    latlng []
    landlocked bool
    borders []
    area int16
    flag string
    demonyms {}
    population int32
}

func main() {
	jsonFile, err := os.Open("./countries.json")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer jsonFile.Close()

	byteValue, _ := io.ReadAll(jsonFile)
	json.Unmarshal(byteValue)
}
