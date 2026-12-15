package fixtures
/*line foo.go:100000000*/
//line bar.go:500

func a() {}
func b() {}
// MATCH:7 /file length is 3 lines, which exceeds the limit of 2/
