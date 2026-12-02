package proc

import (
	"strings"
)

func getOffset(currentLetter byte, targetLetter byte, sequence string) (int, byte) {
	var offset int
	sequenceLength := len(sequence)

	currentIndex := strings.Index(sequence, string(currentLetter))
	targetIndex := strings.Index(sequence, string(targetLetter))

	if currentLetter == targetLetter {
		//fmt.Printf("Current: %s\tTarget: %s\tOffset: %d\n", string(currentLetter), string(targetLetter), sequenceLength)
		return sequenceLength, targetLetter
	}

	if currentIndex > targetIndex {
		offset += sequenceLength
	}

	offset += targetIndex - currentIndex

	//fmt.Printf("Current: %s\tTarget: %s\tOffset: %d\n", string(currentLetter), string(targetLetter), offset)

	return offset, targetLetter

}
