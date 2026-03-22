package fzf

import (
	"regexp"
	"testing"
)

func TestParseRange(t *testing.T) {
	{
		i := ".."
		r, _ := ParseRange(&i)
		if r.begin != rangeEllipsis || r.end != rangeEllipsis {
			t.Errorf("%v", r)
		}
	}
	{
		i := "3.."
		r, _ := ParseRange(&i)
		if r.begin != 3 || r.end != rangeEllipsis {
			t.Errorf("%v", r)
		}
	}
	{
		i := "3..5"
		r, _ := ParseRange(&i)
		if r.begin != 3 || r.end != 5 {
			t.Errorf("%v", r)
		}
	}
	{
		i := "-3..-5"
		r, _ := ParseRange(&i)
		if r.begin != -3 || r.end != -5 {
			t.Errorf("%v", r)
		}
	}
	{
		i := "3"
		r, _ := ParseRange(&i)
		if r.begin != 3 || r.end != 3 {
			t.Errorf("%v", r)
		}
	}
	{
		i := "1..3..5"
		if r, ok := ParseRange(&i); ok {
			t.Errorf("%v", r)
		}
	}
	{
		i := "-3..3"
		if r, ok := ParseRange(&i); ok {
			t.Errorf("%v", r)
		}
	}
}

func TestTokenize(t *testing.T) {
	// AWK-style
	input := "  abc: \n\t def:  ghi  "
	tokens := Tokenize(input, Delimiter{})
	if tokens[0].text.ToString() != "abc: \n\t " || tokens[0].prefixLength != 2 {
		t.Errorf("%s", tokens)
	}

	// With delimiter
	tokens = Tokenize(input, delimiterRegexp(":"))
	if tokens[0].text.ToString() != "  abc:" || tokens[0].prefixLength != 0 {
		t.Error(tokens[0].text.ToString(), tokens[0].prefixLength)
	}

	// With delimiter regex
	tokens = Tokenize(input, delimiterRegexp("\\s+"))
	if tokens[0].text.ToString() != "  " || tokens[0].prefixLength != 0 ||
		tokens[1].text.ToString() != "abc: \n\t " || tokens[1].prefixLength != 2 ||
		tokens[2].text.ToString() != "def:  " || tokens[2].prefixLength != 10 ||
		tokens[3].text.ToString() != "ghi  " || tokens[3].prefixLength != 16 {
		t.Errorf("%s", tokens)
	}
}

func TestTransform(t *testing.T) {
	input := "  abc:  def:  ghi:  jkl"
	{
		tokens := Tokenize(input, Delimiter{})
		{
			ranges, _ := splitNth("1,2,3")
			tx := Transform(tokens, ranges)
			if JoinTokens(tx) != "abc:  def:  ghi:  " {
				t.Errorf("%s", tx)
			}
		}
		{
			ranges, _ := splitNth("1..2,3,2..,1")
			tx := Transform(tokens, ranges)
			if string(JoinTokens(tx)) != "abc:  def:  ghi:  def:  ghi:  jklabc:  " ||
				len(tx) != 4 ||
				tx[0].text.ToString() != "abc:  def:  " || tx[0].prefixLength != 2 ||
				tx[1].text.ToString() != "ghi:  " || tx[1].prefixLength != 14 ||
				tx[2].text.ToString() != "def:  ghi:  jkl" || tx[2].prefixLength != 8 ||
				tx[3].text.ToString() != "abc:  " || tx[3].prefixLength != 2 {
				t.Errorf("%s", tx)
			}
		}
	}
	{
		tokens := Tokenize(input, delimiterRegexp(":"))
		{
			ranges, _ := splitNth("1..2,3,2..,1")
			tx := Transform(tokens, ranges)
			if JoinTokens(tx) != "  abc:  def:  ghi:  def:  ghi:  jkl  abc:" ||
				len(tx) != 4 ||
				tx[0].text.ToString() != "  abc:  def:" || tx[0].prefixLength != 0 ||
				tx[1].text.ToString() != "  ghi:" || tx[1].prefixLength != 12 ||
				tx[2].text.ToString() != "  def:  ghi:  jkl" || tx[2].prefixLength != 6 ||
				tx[3].text.ToString() != "  abc:" || tx[3].prefixLength != 0 {
				t.Errorf("%s", tx)
			}
		}
	}
}

func TestTransformIndexOutOfBounds(t *testing.T) {
	s, _ := splitNth("1")
	Transform([]Token{}, s)
}

func TestParseRangeEdgeCases(t *testing.T) {
	tests := []struct {
		input string
		valid bool
		begin int
		end   int
	}{
		{"", false, 0, 0},
		{"0", false, 0, 0},
		{"0..5", false, 0, 0},
		{"-0", false, 0, 0},
		{"..0", false, 0, 0},
		{"..", true, rangeEllipsis, rangeEllipsis},
		{"-1", true, -1, rangeEllipsis},
		{"-1..-1", true, -1, rangeEllipsis},
		{"1..-1", true, rangeEllipsis, rangeEllipsis},
		{"-1..1", false, 0, 0},
		{"1..1", true, 1, 1},
		{"999", true, 999, 999},
		{"-999", true, -999, -999},
		{"abc", false, 0, 0},
		{"1abc", false, 0, 0},
		{"1..", true, rangeEllipsis, rangeEllipsis},
		{"..1", true, rangeEllipsis, 1},
		{"1..2..3", false, 0, 0},
	}

	for _, tc := range tests {
		r, ok := ParseRange(&tc.input)
		if ok != tc.valid {
			t.Errorf("ParseRange(%q): valid=%v, expected=%v", tc.input, ok, tc.valid)
		}
		if tc.valid && (r.begin != tc.begin || r.end != tc.end) {
			t.Errorf("ParseRange(%q): begin=%d, end=%d, expected begin=%d, end=%d",
				tc.input, r.begin, r.end, tc.begin, tc.end)
		}
	}
}

func TestStripLastDelimiter(t *testing.T) {
	tests := []struct {
		input    string
		delim    Delimiter
		expected string
	}{
		{"foo:bar:baz", delimiterRegexp(":"), "foo:bar:baz"},
		{"foo:bar:", delimiterRegexp(":"), "foo:bar"},
		{"foo:bar:", delimiterRegexp(":$"), "foo:bar"},
		{"foo bar baz", Delimiter{}, "foo bar baz"},
		{"foo bar baz  ", Delimiter{}, "foo bar baz"},
		{"foo\tbar\t", Delimiter{}, "foo\tbar"},
		{"foo", delimiterRegexp(":"), "foo"},
		{"", delimiterRegexp(":"), ""},
		{"", Delimiter{}, ""},
		{"foo:bar:", delimiterRegexp("[;:]"), "foo:bar"},
	}

	for _, tc := range tests {
		result := StripLastDelimiter(tc.input, tc.delim)
		if result != tc.expected {
			t.Errorf("StripLastDelimiter(%q, %v) = %q, expected %q",
				tc.input, tc.delim, result, tc.expected)
		}
	}
}

func TestGetLastDelimiter(t *testing.T) {
	tests := []struct {
		input    string
		delim    Delimiter
		expected string
	}{
		{"foo:bar:baz", delimiterRegexp(":"), ""},
		{"foo:bar:", delimiterRegexp(":"), ":"},
		{"foo:bar:", delimiterRegexp(":$"), ":"},
		{"foo bar baz", Delimiter{}, ""},
		{"foo", delimiterRegexp(":"), ""},
		{"", delimiterRegexp(":"), ""},
		{"foo:bar:", delimiterRegexp("[;:]"), ":"},
		{"foo;bar;", delimiterRegexp("[;:]"), ";"},
	}

	for _, tc := range tests {
		result := GetLastDelimiter(tc.input, tc.delim)
		if result != tc.expected {
			t.Errorf("GetLastDelimiter(%q, %v) = %q, expected %q",
				tc.input, tc.delim, result, tc.expected)
		}
	}
}

func TestJoinTokens(t *testing.T) {
	tests := []struct {
		input    string
		delim    Delimiter
		expected string
	}{
		{"foo bar baz", Delimiter{}, "foo bar baz"},
		{"foo:bar:baz", delimiterRegexp(":"), "foo:bar:baz"},
		{"", Delimiter{}, ""},
		{"foo:bar:", delimiterRegexp(":"), "foo:bar:"},
	}

	for _, tc := range tests {
		tokens := Tokenize(tc.input, tc.delim)
		result := JoinTokens(tokens)
		if result != tc.expected {
			t.Errorf("JoinTokens(Tokenize(%q, %v)) = %q, expected %q",
				tc.input, tc.delim, result, tc.expected)
		}
	}
}

func TestRangesToString(t *testing.T) {
	tests := []struct {
		ranges   []Range
		expected string
	}{
		{[]Range{{1, 1}}, "1"},
		{[]Range{{1, 3}}, "1..3"},
		{[]Range{{rangeEllipsis, rangeEllipsis}}, ".."},
		{[]Range{{1, rangeEllipsis}}, "1.."},
		{[]Range{{rangeEllipsis, 3}}, "..3"},
		{[]Range{{-1, -1}}, "-1"},
		{[]Range{{-3, -1}}, "-3..-1"},
		{[]Range{{1, 1}, {2, 3}}, "1,2..3"},
		{[]Range{}, ""},
	}

	for _, tc := range tests {
		result := RangesToString(tc.ranges)
		if result != tc.expected {
			t.Errorf("RangesToString(%v) = %q, expected %q",
				tc.ranges, result, tc.expected)
		}
	}
}

func TestDelimiterIsAwk(t *testing.T) {
	d := Delimiter{}
	if !d.IsAwk() {
		t.Error("Empty delimiter should be AWK-style")
	}

	d = Delimiter{str: stringPtr(":")}
	if d.IsAwk() {
		t.Error("Delimiter with string should not be AWK-style")
	}

	regex := regexp.MustCompile(":")
	d = Delimiter{regex: regex}
	if d.IsAwk() {
		t.Error("Delimiter with regex should not be AWK-style")
	}
}

func stringPtr(s string) *string {
	return &s
}
