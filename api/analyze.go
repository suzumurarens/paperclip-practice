package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxTextBytes = 65536

type wordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type analysisResult struct {
	Chars int         `json:"chars"`
	Lines int         `json:"lines"`
	Top   []wordCount `json:"top"`
	Words int         `json:"words"`
}

func analyze(program string, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxTextBytes))
		var sizeError *http.MaxBytesError
		switch {
		case errors.As(err, &sizeError):
			writeError(w, http.StatusRequestEntityTooLarge, "文章が長すぎます")
			return
		case err != nil || !utf8.Valid(body):
			writeError(w, http.StatusBadRequest, "文章を読み取れませんでした")
			return
		}

		input := string(body)
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		top, err := readTopWords(ctx, program, input)
		if err != nil {
			log.Printf("%v", err)
			writeError(w, http.StatusInternalServerError, "文章を調べられませんでした")
			return
		}
		total := countText(input)
		writeJSON(w, analysisResult{Chars: total.Chars, Lines: total.Lines, Top: top, Words: total.Words})
	}
}

func readTopWords(ctx context.Context, program, input string) ([]wordCount, error) {
	cmd := exec.CommandContext(ctx, program)
	cmd.Stdin = strings.NewReader(input)
	cmd.WaitDelay = 100 * time.Millisecond
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	top := make([]wordCount, 0, 5)
	if len(output) == 0 {
		return top, nil
	}
	lines, terminated := strings.CutSuffix(string(output), "\n")
	if !terminated || !utf8.Valid(output) || strings.Count(lines, "\n") >= 5 {
		return nil, errors.New("invalid top-words output")
	}
	for _, line := range strings.Split(lines, "\n") {
		rawCount, word, found := strings.Cut(line, "\t")
		count, err := strconv.Atoi(rawCount)
		if !found || err != nil || count < 1 || strconv.Itoa(count) != rawCount ||
			word == "" || strings.IndexFunc(word, unicode.IsSpace) >= 0 {
			return nil, errors.New("invalid top-words row")
		}
		top = append(top, wordCount{Word: word, Count: count})
	}
	return top, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, map[string]string{"error": message})
}
