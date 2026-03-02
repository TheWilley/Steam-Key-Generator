package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
)

/*
	There is some uncertainty to the steam key format structure.

	According to one key distributor (assuming they are telling the truth), they can look however they want:
	- https:www.reddit.com/r/Steam/comments/64xhlt/comment/dg6lpdp/

	-----
	Regarding the key formats - Steam has always (or at least for a very, very long time ;) ) allowed publishers to enter
	their own keys into the Steam database, and these key were always allowed to have non-standard formats.
	------

	According to steam themselves, they can look as one of the following:
	- https:store.steampowered.com/account/registerkey

	-----
	* AAAAA-BBBBB-CCCCC
	* AAAAA-BBBBB-CCCCC-DDDDD-EEEEE
	* 237ABCDGHJLPRST 23
	-----

	The formats this script uses is derived from an already existing generator, which simply takes steam's examples and implements them:
	- https://github.com/a-jean-andreasian/Steam-Key-Generator/blob/4da9cd32cd58c591598289e3f2c64917d5904448/steam_key_generator.py#L70-L72

	-----
	1. Standard keys: generates a 15-symbol Steam key: CVOLP-EZ67M-FCKQF
	2. Extended keys: generates a 25-symbol Steam key: CVOLP-EZ67M-FCKQF-UNYMG-K4KJN
	3. Special keys: generates a 15-symbol special Steam key: 237ABCDGHJLPRST 23
	-----

	I also found a Github Gist which lists a bunch of keys, and a regex which validate them:
	- https://gist.github.com/debiprasadmishra50/c314e71be1a816bae7219e69d92b5945/b1866de499872cdad472ef3fddb8cf546829be1a

	However, it does not take into account "special keys" such as "237ABCDGHJLPRST 23".

	Worth mentioning is also the official doc regarding keys:
	- https://partner.steamgames.com/doc/features/keys%20

	It has no mention of the format, however.
*/

// generateRandomKey produces a cryptographically pseudo-random string divided into
// a specific number of hyphenated sections. It ensures the total character
// length is evenly divisible by sectionCount and validates that the
// provided charset is non-empty before iterating to build the formatted key.
// I've seen rare examples of unevenly distributed section lengths, but then again
// the format seem to vary on a case-by-case basis.
func generateRandomKey(charset string, length int, sectionCount int) (string, error) {
	if sectionCount <= 0 || length <= 0 {
		return "", fmt.Errorf("length and sections must be greater than 0")
	}
	if length%sectionCount != 0 {
		return "", fmt.Errorf("cannot evenly divide length %d by %d sections", length, sectionCount)
	}

	// Evenly distribute chars
	charsPerSection := length / sectionCount
	charsList := strings.Split(charset, "")

	if len(charsList) == 0 {
		return "", fmt.Errorf("chars string cannot be empty")
	}

	var result strings.Builder

	for s := range sectionCount {
		// Pre-allocate memory
		// Since byte is mutable we don't create redundant copies
		section := make([]byte, charsPerSection)
		for i := range charsPerSection {
			// Set individual byte
			section[i] = charset[rand.IntN(len(charset))]
		}

		result.Write(section)

		// No need to hyphenate singular sections
		if s < sectionCount-1 {
			result.WriteString("-")
		}
	}

	return result.String(), nil
}

// newSteamKey generates a formatted steam key based on a specified generation type.
// Supported types:
// - "standard": 15 characters, 3 sections (e.g., XXXXX-XXXXX-XXXXX)
// - "extended": 25 characters, 5 sections (e.g., XXXXX-XXXXX-XXXXX-XXXXX-XXXXX)
// - "special": 15 characters, 1 section (e.g., XXXXXXXXXXXXXXX)
// Returns an error if an invalid type is provided or if the underlying randomization fails.
func newSteamKey(genType string, charset string) (string, error) {
	switch genType {
	case "standard":
		key, err := generateRandomKey(charset, 15, 3)
		if err != nil {
			return "", fmt.Errorf("failed to generate: %w", err)
		}
		return key, nil
	case "extended":
		key, err := generateRandomKey(charset, 25, 5)
		if err != nil {
			return "", fmt.Errorf("failed to generate: %w", err)
		}
		return key, nil
	case "special":
		key, err := generateRandomKey(charset, 15, 1)
		if err != nil {
			return "", fmt.Errorf("failed to generate: %w", err)
		}
		return key, nil
	default:
		return "", fmt.Errorf("unknown generation type, must be one of \"standard\", \"extended\" or \"special\"")
	}
}

// runesToString converts a slice of integer ASCII codes into their corresponding
// string representation. It builds the final string by iterating
// over each code, converting it to a rune, and appending it to a strings.Builder.
func runesToString(asciiCodes []int) string {
	var result strings.Builder
	for _, code := range asciiCodes {
		result.WriteString(string(rune(code)))
	}
	return result.String()
}

// generateIntSequence returns a slice of integers starting from "start" (inclusive)
// up to "end" (exclusive). It returns an error if "start" is not strictly
// less than "end". The resulting slice has a capacity and length equal to
// "end" - "start".
func generateIntSequence(start, end int) ([]int, error) {
	if end <= start {
		return nil, fmt.Errorf("start (%d) must be less than end (%d)", start, end)
	}

	length := end - start
	rnge := make([]int, length)

	for i := range length {
		rnge[i] = start + i
	}

	return rnge, nil
}

// generateCharset constructs an alphanumeric string containing all uppercase
// English letters (A-Z) and digits (0-9). It utilizes ASCII character
// codes 65-89 and 48-56 to build the sequence before returning the
// concatenated result.
func generateCharset() string {
	letters, _ := generateIntSequence(65, 90)
	digits, _ := generateIntSequence(48, 57)

	return runesToString(letters) + runesToString(digits)
}

// run executes the core CLI logic by parsing flags from the provided arguments.
// It requires the -type flag (e.g., "standard", "extended", "special") to
// generate a formatted key using an alphanumeric charset. The resulting
// key is written to the provided stdout writer, returning an error if
// flag parsing fails or key generation encounters an issue.
func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("steamkey", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	keyType := flags.String("type", "standard", "Type of key (standard or extended)")

	// Flag does not exist
	if err := flags.Parse(args); err != nil {
		return err
	}

	// No flags provided
	if flags.NFlag() == 0 {
		return fmt.Errorf("missing required flag: -type. Supported types: standard, extended, special")
	}

	charset := generateCharset()
	key, err := newSteamKey(*keyType, charset)
	if err != nil {
		return err
	}

	fmt.Fprintln(stdout, key)
	return nil
}

// parseCliArgs serves as the entry point for CLI execution, delegating argument
// processing to the run function. It routes the generated key to stdout and
// any execution errors to stderr. Returns an exit code of 0 on success
// or 1 if an error occurs.
func parseCliArgs(stdout io.Writer, stderr io.Writer) int {
	if err := run(os.Args[1:], stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}

// main serves as the programs's entry point.
func main() {
	os.Exit(parseCliArgs(os.Stdout, os.Stderr))
}
