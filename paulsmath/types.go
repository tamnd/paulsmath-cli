package paulsmath

// Section is one section from Paul's Online Math Notes.
type Section struct {
	Rank   int    `json:"rank"   csv:"rank"   tsv:"rank"`
	Course string `json:"course" csv:"course" tsv:"course"`
	Title  string `json:"title"  csv:"title"  tsv:"title"`
	URL    string `json:"url"    csv:"url"    tsv:"url"`
}

// Info holds aggregate statistics about the Paul's Online Math Notes site.
type Info struct {
	TotalCourses  int    `json:"total_courses"`
	TotalSections int    `json:"total_sections"`
	Courses       string `json:"courses"`
	SiteURL       string `json:"site_url"`
}
