package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/gocarina/gocsv"
)

type Word struct {
	Word string `csv:"word"`
}

func main() {
	encryptedMessage := "Xg yxwpze ukzxsmkl, T, Ftter Siczbgrxzv, lmlro pxkp xzltr, syxjexo fj bax eeds uxqscm nl, xmylynw sq bax denzbytgpa uhcr mg hnc Rtkh Gtgz igvpwewkl. Hi lzx by xsm fbowe wy vcmdql. Gtgz Vbvz Hzot bd ee etk lklqgle e qik kpenpbgr wewkf zj oqlmfvmigvp eyl hy wilaa. Gtgz Vbvz'w pkhgzqj ql ulhwg pxlopvxw, l gzvlxbypvvx zj nikxwidagxdw lvw bcvpaihywtjbetxj wy msi aikm zj xigtrixmgm, mye ielz sy bax nswtxvemgm yttpfzx mz qlsx alvo kahtgpa tgo tcmitci qwk t yih, utw lkp."
	asBytes := preProcess(encryptedMessage)

	wordsMap := getWordsMap()

	var mostScore int
	var bestSentence string
	var bestWord string

	for word := range wordsMap {
		word = strings.ToLower(word)
		wordBytes := []byte(word)
		for i := 0; i < len(wordBytes); i++ {
			wordBytes[i] = wordBytes[i] - 'a'
		}
		i := 0

		var sentence1, sentence2 strings.Builder
		for j := 0; j < len(asBytes); j++ {
			if asBytes[j] != ' ' {
				symb1 := asBytes[j] + int(wordBytes[i])
				symb2 := asBytes[j] - int(wordBytes[i])
				if symb1 > 25 {
					symb1 -= 26
				}
				if symb2 < 0 {
					symb2 += 26
				}
				i = (i + 1) % len(word)
				sentence1.WriteByte(byte(symb1) + 'a')
				sentence2.WriteByte(byte(symb2) + 'a')
			} else {
				sentence1.WriteByte(' ')
				sentence2.WriteByte(' ')
			}
		}

		arr1 := strings.Split(sentence1.String(), " ")
		arr2 := strings.Split(sentence2.String(), " ")
		score1 := 0
		score2 := 0
		for k := 0; k < len(arr1); k++ {
			if _, ok := wordsMap[arr1[k]]; ok {
				score1++
			}
		}
		for k := 0; k < len(arr2); k++ {
			if _, ok := wordsMap[arr2[k]]; ok {
				score2++
			}
		}
		if score1 > mostScore {
			mostScore = score1
			bestSentence = sentence1.String()
			bestWord = word
		}
		if score2 > mostScore {
			mostScore = score2
			bestSentence = sentence2.String()
			bestWord = word
		}
	}

	fmt.Println(bestSentence)
	fmt.Println(bestWord)
}

func getWordsMap() map[string]struct{} {
	in, err := os.Open("dict.csv")
	if err != nil {
		panic(err)
	}
	defer in.Close()

	var words []*Word

	if err := gocsv.UnmarshalFile(in, &words); err != nil {
		panic(err)
	}

	wordsMap := make(map[string]struct{})
	for _, word := range words {
		wordsMap[strings.ToLower(word.Word)] = struct{}{}
	}

	return wordsMap
}

func preProcess(s string) []int {
	s = strings.ToLower(s)
	var asBytes []int
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			asBytes = append(asBytes, int(s[i])-int('a'))
		}
		if s[i] == ' ' {
			asBytes = append(asBytes, ' ')
		}
	}

	return asBytes
}
