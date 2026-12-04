package main

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

// parseBarcodes parses newline-separated barcodes, skipping blank lines and validating characters.
func parseBarcodes(data string) ([]string, error) {
	var barcodes []string
	for rowIdx, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		for colIdx := 0; colIdx < len(line); colIdx++ {
			switch line[colIdx] {
			case 'r', 'o', 'y', 'g', 'b', 'v', '?':
			default:
				return nil, fmt.Errorf("invalid character %q at line %d, col %d", line[colIdx], rowIdx+1, colIdx+1)
			}
		}

		barcodes = append(barcodes, line)
	}

	return barcodes, nil
}

// shortestRepeatingPatternLength finds the smallest piece length N without non-'?' column clashes.
func shortestRepeatingPatternLength(barcode string) int {
	unique := make(map[byte]bool)
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != '?' {
			unique[barcode[i]] = true
		}
	}

	minLen := len(unique)
	if minLen < 1 {
		minLen = 1
	}

	for n := minLen; n <= len(barcode); n++ {
		var pieces []string
		for i := 0; i < len(barcode); i += n {
			end := i + n
			if end <= len(barcode) {
				pieces = append(pieces, barcode[i:end])
			} else {
				piece := barcode[i:] + strings.Repeat("?", end-len(barcode))
				pieces = append(pieces, piece)
			}
		}

		clashed := false
		for pos := 0; pos < n; pos++ {
			var expected byte
			for _, piece := range pieces {
				ch := piece[pos]
				if ch == '?' {
					continue
				}
				if expected == 0 {
					expected = ch
				} else if ch != expected {
					clashed = true
					break
				}
			}
			if clashed {
				break
			}
		}

		if !clashed {
			return n
		}
	}

	return len(barcode)
}

func (s *Server) Day4Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	barcodes, err := parseBarcodes(req.GetData())
	if err != nil {
		return nil, err
	}

	var total int64
	for _, b := range barcodes {
		total += int64(shortestRepeatingPatternLength(b))
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}

func (s *Server) Day4Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	barcodes, err := parseBarcodes(req.GetData())
	if err != nil {
		return nil, err
	}
	if len(barcodes) == 0 {
		return &pb.SolveResponse{BigAnswer: 0}, nil
	}

	compacted := strings.Join(barcodes, "")
	return &pb.SolveResponse{BigAnswer: int64(shortestRepeatingPatternLength(compacted))}, nil
}
