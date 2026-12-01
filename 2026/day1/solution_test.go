package day1

import (
	"bufio"
	"embed"
	"errors"
	"fmt"
	"io"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	_ "embed"
)

func TestMostFrequentMultiplication(t *testing.T) {
	answer := mostFrequentMultiplication(
		[]int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}, 3)

	require.Equal(t, 186276, answer)
}

func TestLeastFrequentMultiplication(t *testing.T) {
	answer := leastFrequentMultiplication(
		[]int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}, 3)

	require.Equal(t, 193050, answer)
}

//go:embed input.txt
var input embed.FS

func TestAnswer(t *testing.T) {
	file, err := input.Open("input.txt")
	require.NoError(t, err)
	defer file.Close()

	r := bufio.NewReader(file)

	var inputArr []int
	for {
		line, _, err := r.ReadLine()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			require.NoError(t, err)
		}

		x, err := strconv.Atoi(string(line))
		require.NoError(t, err)
		inputArr = append(inputArr, x)
	}

	fmt.Printf("%d\n%d\n", mostFrequentMultiplication(inputArr, 3), leastFrequentMultiplication(inputArr, 3))
}
