package main

import "testing"

var (
	handmaidsTale = Book{
		Author: "Margaret Atwood", Title: "The Handmaid's Tale",
	}
	oryxAndCrake = Book{
		Author: "Margaret Atwood", Title: "Oryx and Crake",
	}
	theBellJar = Book{Author: "Sylvia Plath", Title: "The Bell Jar"}
	janeEyre   = Book{Author: "Charlotte Brontë", Title: "Jane Eyre"}
)

func equalBooks(t *testing.T, A []Book, B []Book) bool {

	t.Helper()
	if len(A) != len(B) {
		return false
	}

	for i := range A {
		if A[i] != B[i] {
			return false
		}
	}

	return true
}

func equalBookworms(t *testing.T, A []Bookworm, B []Bookworm) bool {
	// Need to go through each bookworm and compare
	// Return false if it does not finish
	t.Helper()

	if len(A) != len(B) {
		return false
	}

	for i := range A {
		if A[i].Name != B[i].Name {
			return false
		}

		if !equalBooks(t, A[i].Books, B[i].Books) {
			return false
		}
	}

	return true

}

func TestLoadBookworms_Success(t *testing.T) {
	type testCase struct {
		bookwormsFile string
		want          []Bookworm
		wantErr       bool
	}
	tests := map[string]testCase{
		"file exists": {
			bookwormsFile: "testdata/bookworms.json",
			want: []Bookworm{
				{Name: "Fadi", Books: []Book{handmaidsTale, theBellJar}},
				{Name: "Peggy", Books: []Book{oryxAndCrake, handmaidsTale, janeEyre}},
			},
			wantErr: false,
		},
		"file doesn't exist": {
			bookwormsFile: "testdata/no_file_here.json",
			want:          nil,
			wantErr:       true,
		},

		"invalid JSON": {
			bookwormsFile: "testdata/invalid.json",
			want:          nil,
			wantErr:       true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := loadBookworms(tc.bookwormsFile)

			if err == nil && tc.wantErr == true {
				t.Fatalf("Expected error but did not get one!")
			}

			if err != nil && tc.wantErr == false {
				t.Fatalf("Got an error: %q, but did not expect one", err)
			}

			if !equalBookworms(t, got, tc.want) {
				t.Fatalf("expected: %q, got: %q", tc.want, got)
			}
		})
	}

}

// euqalBooksCount is a helper to test the equality of two maps

func equalBooksCount(t *testing.T, got, want map[Book]uint) bool {
	t.Helper()

	if len(got) != len(want) {
		return false
	}

	for book, targetCount := range want {
		count, ok := got[book]

		if !ok || targetCount != count {
			return false
		}
	}
	return true
}

// Some vars for test case
var drew = Bookworm{Name: "Drew", Books: []Book{handmaidsTale, theBellJar}}
var sam = Bookworm{Name: "Sam", Books: []Book{handmaidsTale, theBellJar}}

func TestBooksCount(t *testing.T) {

	wantCounts := map[Book]uint{handmaidsTale: 2, theBellJar: 2}
	worms := []Bookworm{drew, sam}
	type testBookCount struct {
		input []Bookworm
		want  map[Book]uint
	}

	tests := map[string]testBookCount{
		"NormalCount": {
			input: worms,
			want:  wantCounts,
		},
		"Empty": {
			input: nil,
			want:  nil,
		},
		"OnlyOneWorm": {
			input: []Bookworm{drew, Bookworm{Name: "Brendan", Books: nil}},
			want:  map[Book]uint{handmaidsTale: 1, theBellJar: 1},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Now wee need to go through all of the cases
			got := booksCount(tc.input)

			if !equalBooksCount(t, got, tc.want) {
				t.Fatalf("The book counts are not equal. want: %q got: %q", tc.want, got)
			}
		})
	}
}

// Tests for testing the finc common books function

func TestFindCommonBooks(t *testing.T) {
	tests := map[string]struct {
		input []Bookworm
		want  []Book
	}{
		"SameBooks": {
			input: []Bookworm{drew, sam},
			want:  []Book{handmaidsTale, theBellJar},
		},
		"NoOverlap":   {},
		"MoreThanTwo": {},
	}

	for name, tc := range tests {
		t.Run(name, func(*testing.T) {
			common := findCommonBooks(tc.input)
			if !equalBooks(t, common, tc.want) {
				t.Fatalf("The common books are not correct, want: %q, got: %q", tc.want, common)
			}
		})
	}
}
