// Filename: internal/handlers/handlers.go
// Package handlers contains all HTTP handler functions for the application
package handlers

import (
	"net/http"
)

// HomeHandler displays a welcome message with name and semester project information
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	message := `Welcome to My Web Application!

Name: Jennessa Sierra
Semester Project: Medical Appointment Scheduling System
Why: I wanted to create an interactive platform that showcases my skills, projects, and growth as a developer.
This topic pulled my interest because my partner is in the medical field, and I saw an opportunity to explore where our respective passions intersect.`
	w.Write([]byte(message))
}

// AboutHandler displays personal information
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	message := `About Me

Hi there! My name is Jennessa Sierra, and I'm in my second semester of the Bachelor of Information Technology program at UB.
I'm passionate about the ever-evolving world of technology and excited to expand my skillset with the knowledge I hope to gain from this course.`
	w.Write([]byte(message))
}

// ContactHandler displays contact information
func ContactHandler(w http.ResponseWriter, r *http.Request) {
	message := `Get in touch!

Email: jenn.sierra@outlook.com
GitHub: github.com/jennxsierra

Feel free to reach out! I'm always open to collaboration, feedback, and new opportunities.`
	w.Write([]byte(message))
}

// QuoteHandler displays an inspirational quote
func QuoteHandler(w http.ResponseWriter, r *http.Request) {
	message := `My favorite inspirational quote is:

"Through the thorns, to the stars."
- If We Were Villains by M.L. Rio`

	w.Write([]byte(message))
}
