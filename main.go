package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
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

func fixSpacing(contents []byte) string {
	sentence := strings.TrimSpace(string(contents))
	re := regexp.MustCompile(`\(`)
	matches := re.FindAllStringIndex(sentence, -1)
	fmt.Println(matches)

	var result string
	last := 0 //remembers where we left off in a sentence

	for _, match := range matches {
		pos := match[0]
		result += sentence[last:pos]
		fmt.Println(pos)
		fmt.Println(result)
		if pos > 0 && sentence[pos-1] != ' ' {
			result += " "
		}
		last = pos
		fmt.Println(last)
	}
	fmt.Println(result)
	return result
}

func processModifiers(outputFileName string, contents []byte) {
	// seperate content to words
	// find brackets
	// identify position in sentence(aka the array so if its position is 1 then the word to edit is 0)
	// identify what is written between those brackets
	// find out the word before the bracket
	sentence := fixSpacing(contents)
	// find paranthesis
	re := regexp.MustCompile(`\([^)]*\)`)
	matches := re.FindAllStringIndex(sentence, -1)
	// fmt.Println(matches)

	var modifiedSentencesArray []string

	// cap position
	// matches returns something like [[4 9]] so we can assume the last number is 3
	// How do i get 4?
	for index, match := range matches {
		modifier := sentence[match[0]:match[1]]
		firstIndex := sentence[:match[0]]
		trimmed := strings.TrimSpace(firstIndex)
		sentenceArray := strings.Split(trimmed, " ")
		lastWord := sentenceArray[len(sentenceArray)-1]

		// position of last word in sentence.
		lastWordLen := len(lastWord)
		lastWordFirstIndex := match[0] - lastWordLen - 1 //-1 for the unaccounted space.

		// apply modifiers
		modifiedWord := applyModifiers(modifier, lastWord)

		// strings in Go are immutable apparently. so we need to reconstruct it.
		// sentence[lastWordFirstIndex:lastWordLastIndex] = modifiedWord wont work sadly
		// we are reconstructing it based on the matches locations so we know where modifiedWord is
		//and where the () are so we need to use the index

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
}

func applyModifiers(modifier string, word string) string {
	switch modifier {
	case "(hex)":
		hex, err := strconv.ParseInt(word, 16, 64)
		if err != nil {
			fmt.Println(err)
		}
		// fmt.Println(hex)
		return strconv.FormatInt(hex, 10)
	case "(bin)":
		num, err := strconv.ParseInt(word, 2, 64)
		if err != nil {
			fmt.Println(err)
		}
		return strconv.FormatInt(num, 10)
	case "(cap)":
		return strings.ToTitle(word)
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
