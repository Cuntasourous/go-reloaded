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

	fmt.Println(string(contents))
	return contents
}

func outputFile(filePath string, contents []byte) {
	output := os.WriteFile(filePath, contents, 0644)
	readFile(filePath)
	fmt.Println(output)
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
	fmt.Println(matches)

	var modifiedSentencesArray []string

	// cap position
	// matches returns something like [[4 9]] so we can assume the last number is 3
	// How do i get 4?
	for index, match := range matches {
		fmt.Println(index)
		fmt.Println(match)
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
		lastWordLastIndex := match[0]
		// fmt.Println(lastWordFirstIndex)
		fmt.Printf("HERE: %s \n", sentence[lastWordFirstIndex:lastWordLastIndex])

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

		// newSentence := sentence[:lastWordFirstIndex] + modifiedWord + sentence[lastWordLastIndex:len(sentence)-1]
		// var modifiedSentence string
		// if index == 0 {
		// 	modifiedSentence = sentence[:lastWordFirstIndex] + modifiedWord + sentence[:matches[index][0]]
		// 	// modifiedSentence = sentence[matches[index-1][1]:lastWordFirstIndex] + modifiedWord + sentence[:matches[index][0]]
		// } else {
		// 	modifiedSentence = sentence[matches[index-1][1]:lastWordFirstIndex] + modifiedWord + sentence[:matches[index][0]]
		// 	// modifiedSentence = sentence[:lastWordFirstIndex] + modifiedWord + sentence[:matches[index][0]]
		// }
		// fmt.Printf("FIRST SENTENCE:%s \n\n\n", firstSentenceOnly)
		// fmt.Printf("MODIFIED SENTENCE:%s \n\n\n", modifiedSentence)
		// fmt.Printf("LAST SENTENCE:%s \n\n\n", lastTrailingSentence)
		modifiedSentencesArray = append(modifiedSentencesArray, firstSentenceOnly)
		modifiedSentencesArray = append(modifiedSentencesArray, modifiedSentence)

		// replace the last word
		// sentenceArray[len(sentenceArray)-1] = modifiedWord
		// finalSentence := string(strings.Join(sentenceArray, " "))
		// fmt.Printf("final %s \n", finalSentence)
		// stitch the sentence back together with the word replaced
		//

		//ok so this gives us the placement of the caps now we need to seperate the sentence based on ()
		// I am a teacher (cap)
		//and I teach abc (lowercase)
		//is a demon
	}

	// last trailing sentence
	var lastTrailingSentence string
	lastMatchIndex := matches[(len(matches) - 1)][1]
	lastTrailingSentence = sentence[lastMatchIndex:]
	modifiedSentencesArray = append(modifiedSentencesArray, lastTrailingSentence)

	fmt.Println(strings.TrimSpace(strings.Join(modifiedSentencesArray, "")))

	// startingPoint := matches[0][0]
	// endingPoint := matches[0][1]

	// firstPart := sentence[0:startingPoint]

	// we wanna seperate sentences by brackets actually.

	// firstPart := sentence[0:3]
	// // fetch the last word
	// word :=
	// fmt.Println(word)

	// sentenceArray := strings.Split(string(contents), " ")
	// for _, word := range sentenceArray {
	// 	fmt.Println(word)
	// }

	// outputFile(outputFileName, contents)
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
