package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func readFile(filePath string) []byte {
	// go inside the file and fetch the contents inside
	contents, err := os.ReadFile(filePath)

	if err != nil {
		fmt.Println(err)
	}

	// fmt.Println(string(contents))
	return contents
}

func outputFile(filePath string, contents string) {
	os.WriteFile(filePath, []byte(contents), 0644)
	readFile(filePath)
	// fmt.Println(output)
	// check if it worked
	Newcontents := readFile(filePath)
	if len(Newcontents) == len([]byte(contents)) {
		fmt.Println("File output successful!")
		return
	}
}

func readArgs() {
	if len(os.Args) < 3 {
		fmt.Println("Run this command: go run . inputfile.txt outputfile.txt")
		return //exit the function if theres error
	}

	inputFile := os.Args[1]
	outputFileName := os.Args[2]

	contents := readFile(inputFile)
	// outputFile(outputFileName, contents)
	processModifiers(outputFileName, contents)
}

func processModifiers(outputFileName string, contents []byte) {
	// seperate content to words
	// find brackets
	// identify position in sentence(aka the array so if its position is 1 then the word to edit is 0)
	// identify what is written between those brackets
	// find out the word before the bracket
	sentence := string(contents)

	// find paranthesis
	re := regexp.MustCompile(`\([^)]*\)`)
	matches := re.FindAllStringIndex(sentence, -1)
	// fmt.Println(matches)

	var modifiedSentencesArray []string

	// cap position
	// matches returns something like [[4 9]] so we can assume the last number is 3
	// How do i get 4?
	for index, match := range matches {
		// fmt.Println(index)
		// fmt.Println(match)
		modifier := sentence[match[0]:match[1]]
		// fmt.Println(modifier)
		firstIndex := sentence[:match[0]]
		trimmed := strings.TrimSpace(firstIndex)
		// fmt.Println(trimmed)
		sentenceArray := strings.Split(trimmed, " ")
		// fmt.Println(sentenceArray)
		lastWord := sentenceArray[len(sentenceArray)-1]
		// lastWord := sentenceArray[len(sentenceArray) - 1]
		// fmt.Println(lastWord)
		// position of last word in sentence.
		lastWordLen := len(lastWord)
		// lenSentence := len(sentence)
		// fmt.Printf("the length of last word is %s and length of sentence is %s", lastWordLen, lenSentence)
		// so the position of the index is match[0] + len(lastWord)
		lastWordFirstIndex := match[0] - lastWordLen - 1 //-1 for the unaccounted space.
		// lastWordLastIndex := match[0]
		// fmt.Println(lastWordFirstIndex)
		// fmt.Printf("HERE: %s \n", sentence[lastWordFirstIndex:lastWordLastIndex])

		// apply modifiers
		modifiedWord := applyModifiers(modifier, lastWord)
		// fmt.Println(modifiedWord)

		// add modifiedWord instead of the one we have
		// strings in Go are immutable apparently. so we need to reconstruct it.
		// sentence[lastWordFirstIndex:lastWordLastIndex] = modifiedWord
		var firstSentenceOnly string
		if index == 0 {
			firstSentenceOnly = sentence[:lastWordFirstIndex] + modifiedWord
		}

		var modifiedSentence string
		if index != 0 {
			modifiedSentence = sentence[matches[index-1][1]:lastWordFirstIndex] + modifiedWord
		}

		// append sentences to ModifiedSentenceArray
		modifiedSentencesArray = append(modifiedSentencesArray, firstSentenceOnly)
		modifiedSentencesArray = append(modifiedSentencesArray, modifiedSentence)
	}

	// last trailing sentence
	var lastTrailingSentence string
	lastMatchIndex := matches[(len(matches) - 1)][1]
	lastTrailingSentence = sentence[lastMatchIndex:]
	modifiedSentencesArray = append(modifiedSentencesArray, lastTrailingSentence)
	modifiedSentence := strings.TrimSpace(strings.Join(modifiedSentencesArray, ""))

	// output into file
	outputFile(outputFileName, modifiedSentence)

	// fmt.Println(strings.TrimSpace(strings.Join(modifiedSentencesArray, "")))
}

func applyModifiers(modifier string, word string) string {
	switch modifier {
	case "(up)":
		return strings.ToUpper(word)
	case "(low)":
		return strings.ToLower(word)
	}
	return word
}

func main() {
	readArgs()
}
