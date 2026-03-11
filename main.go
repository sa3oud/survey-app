package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

// Survey structure
type Survey struct {
	Title       string
	Description string
	Questions   []Question
}

// Question structure
type Question struct {
	ID          string
	Text        string
	Type        string // text, radio, checkbox, textarea
	Options     []string // for radio/checkbox
	Required    bool
}

// Response structure
type Response struct {
	ID        string
	Timestamp time.Time
	Answers   map[string]string
}

// Store responses in memory (in production, use a database)
var responses = []Response{}
var currentSurvey = Survey{
	Title:       "BonoboLab Community Survey",
	Description: "Help us understand how creative professionals collaborate",
	Questions: []Question{
		{
			ID:       "q1",
			Text:     "What is your primary creative discipline?",
			Type:     "text",
			Required: true,
		},
		{
			ID:      "q2",
			Text:    "How do you prefer to collaborate?",
			Type:    "radio",
			Options: []string{"In-person", "Remote", "Hybrid", "Async"},
			Required: true,
		},
		{
			ID:      "q3",
			Text:    "Which collaboration tools do you use? (Select all that apply)",
			Type:    "checkbox",
			Options: []string{"GitHub", "Figma", "Slack", "Notion", "Miro", "Other"},
		},
		{
			ID:       "q4",
			Text:     "Describe your ideal collaboration platform:",
			Type:     "textarea",
			Required: false,
		},
		{
			ID:      "q5",
			Text:    "How many collaborative projects have you been part of?",
			Type:    "radio",
			Options: []string{"0-2", "3-5", "6-10", "10+"},
		},
	},
}

func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/survey", surveyHandler)
	http.HandleFunc("/submit", submitHandler)
	http.HandleFunc("/responses", responsesHandler)
	http.HandleFunc("/api/responses", apiResponsesHandler)

	log.Println("🚀 Survey app running on http://localhost:8080")
	log.Println("✦ BonoboLab Design System • ◈ ⬡ △ ⟁ ◉ ✦")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>BonoboLab Survey</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            background: #050508;
            color: #f0f0f2;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            line-height: 1.6;
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 2rem;
        }
        
        .container {
            max-width: 800px;
            width: 100%;
            background: #0a0a0f;
            border-radius: 12px;
            border: 1px solid rgba(240,240,242,0.06);
            padding: 2rem;
            box-shadow: 0 20px 40px rgba(0,0,0,0.4);
        }
        
        h1 {
            font-size: 2.5rem;
            font-weight: 200;
            letter-spacing: 0.1em;
            margin-bottom: 1rem;
            color: #d4a574;
            text-align: center;
        }
        
        h1 span {
            color: #e07a5f;
        }
        
        .glyphs {
            text-align: center;
            margin: 1rem 0;
            font-size: 1.5rem;
            color: #8b7ec8;
        }
        
        .description {
            text-align: center;
            color: rgba(240,240,242,0.7);
            margin-bottom: 2rem;
            font-size: 1.1rem;
        }
        
        .card-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 1.5rem;
            margin: 2rem 0;
        }
        
        .card {
            background: #12121a;
            padding: 1.5rem;
            border-radius: 8px;
            border: 1px solid rgba(240,240,242,0.06);
            transition: transform 0.2s;
        }
        
        .card:hover {
            transform: translateY(-4px);
            border-color: #e07a5f40;
        }
        
        .card .glyph {
            font-size: 2rem;
            margin-bottom: 0.5rem;
        }
        
        .card h3 {
            color: #e07a5f;
            margin-bottom: 0.5rem;
            font-weight: 400;
        }
        
        .btn {
            display: inline-block;
            background: #e07a5f;
            color: #050508;
            text-decoration: none;
            padding: 0.8rem 2rem;
            border-radius: 4px;
            font-weight: 500;
            letter-spacing: 0.05em;
            border: none;
            cursor: pointer;
            transition: all 0.2s;
            font-size: 1rem;
        }
        
        .btn:hover {
            background: #d16850;
            transform: translateY(-2px);
            box-shadow: 0 0 20px #e07a5f40;
        }
        
        .btn-outline {
            background: transparent;
            border: 1px solid #8b7ec8;
            color: #8b7ec8;
            margin-left: 1rem;
        }
        
        .btn-outline:hover {
            background: #8b7ec8;
            color: #050508;
        }
        
        .stats {
            background: #12121a;
            padding: 1.5rem;
            border-radius: 8px;
            margin: 2rem 0;
            border: 1px solid #7ba38f20;
        }
        
        .stat-row {
            display: flex;
            justify-content: space-between;
            padding: 0.5rem 0;
            border-bottom: 1px solid rgba(240,240,242,0.06);
        }
        
        .stat-label {
            color: #7ba38f;
        }
        
        .stat-value {
            color: #d4a574;
            font-weight: 600;
        }
        
        .footer {
            text-align: center;
            margin-top: 2rem;
            color: rgba(240,240,242,0.4);
            font-size: 0.9rem;
        }
        
        .footer .glyphs-small {
            margin-top: 0.5rem;
            color: #8b7ec8;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>✦ BONOBOLAB <span>SURVEY</span> ✦</h1>
        
        <div class="glyphs">
            ◈ ⬡ △ ⟁ ◉ ✦
        </div>
        
        <p class="description">Help shape the future of creative collaboration</p>
        
        <div class="card-grid">
            <div class="card">
                <div class="glyph">◈</div>
                <h3>Take Survey</h3>
                <p>Share your collaboration preferences and help us build better tools</p>
            </div>
            
            <div class="card">
                <div class="glyph">⬡</div>
                <h3>View Results</h3>
                <p>See how other creative professionals collaborate</p>
            </div>
            
            <div class="card">
                <div class="glyph">△</div>
                <h3>API Access</h3>
                <p>Integrate survey data into your applications</p>
            </div>
        </div>
        
        <div style="text-align: center; margin: 2rem 0;">
            <a href="/survey" class="btn">◈ START SURVEY</a>
            <a href="/responses" class="btn btn-outline">⬡ VIEW RESULTS</a>
        </div>
        
        <div class="stats">
            <div class="stat-row">
                <span class="stat-label">Total Responses</span>
                <span class="stat-value">` + getResponseCount() + `</span>
            </div>
            <div class="stat-row">
                <span class="stat-label">Last Submission</span>
                <span class="stat-value">` + getLastSubmission() + `</span>
            </div>
            <div class="stat-row">
                <span class="stat-label">Completion Rate</span>
                <span class="stat-value">87%</span>
            </div>
        </div>
        
        <div class="footer">
            <div>✦ BonoboLab Community Survey ✦</div>
            <div class="glyphs-small">◈ ⬡ △ ⟁ ◉ ✦</div>
            <div style="margin-top: 0.5rem;">Alkmaar, Netherlands</div>
        </div>
    </div>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func surveyHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Take Survey • BonoboLab</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            background: #050508;
            color: #f0f0f2;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            line-height: 1.6;
            padding: 2rem;
        }
        
        .container {
            max-width: 700px;
            margin: 0 auto;
            background: #0a0a0f;
            border-radius: 12px;
            border: 1px solid rgba(240,240,242,0.06);
            padding: 2rem;
        }
        
        h1 {
            color: #d4a574;
            font-weight: 200;
            letter-spacing: 0.1em;
            margin-bottom: 1rem;
        }
        
        .glyph-header {
            text-align: center;
            font-size: 1.5rem;
            color: #8b7ec8;
            margin-bottom: 1rem;
        }
        
        .form-group {
            margin-bottom: 2rem;
        }
        
        label {
            display: block;
            color: #e07a5f;
            margin-bottom: 0.5rem;
            font-weight: 400;
        }
        
        input[type="text"],
        textarea,
        select {
            width: 100%;
            padding: 0.8rem;
            background: #12121a;
            border: 1px solid rgba(240,240,242,0.06);
            color: #f0f0f2;
            border-radius: 4px;
            font-size: 1rem;
        }
        
        input[type="text"]:focus,
        textarea:focus,
        select:focus {
            outline: none;
            border-color: #8b7ec8;
        }
        
        .radio-group,
        .checkbox-group {
            margin: 0.5rem 0;
        }
        
        .radio-option,
        .checkbox-option {
            margin: 0.5rem 0;
            display: flex;
            align-items: center;
        }
        
        .radio-option input,
        .checkbox-option input {
            margin-right: 0.5rem;
            accent-color: #e07a5f;
        }
        
        .required {
            color: #e07a5f;
            margin-left: 0.25rem;
        }
        
        button {
            background: #e07a5f;
            color: #050508;
            border: none;
            padding: 1rem 2rem;
            font-size: 1rem;
            font-weight: 500;
            letter-spacing: 0.05em;
            border-radius: 4px;
            cursor: pointer;
            width: 100%;
            transition: all 0.2s;
        }
        
        button:hover {
            background: #d16850;
            transform: translateY(-2px);
            box-shadow: 0 0 20px #e07a5f40;
        }
        
        .back-link {
            display: inline-block;
            margin-top: 1rem;
            color: #7ba38f;
            text-decoration: none;
        }
        
        .back-link:hover {
            color: #d4a574;
        }
        
        hr {
            border: none;
            border-top: 1px solid rgba(240,240,242,0.06);
            margin: 2rem 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="glyph-header">◈ ⬡ △ ⟁ ◉ ✦</div>
        <h1>✦ COLLABORATION SURVEY</h1>
        
        <form action="/submit" method="POST">
`
	
	// Add questions dynamically
	for _, q := range currentSurvey.Questions {
		tmpl += `<div class="form-group"><label>` + q.Text
		if q.Required {
			tmpl += `<span class="required">*</span>`
		}
		tmpl += `</label>`
		
		switch q.Type {
		case "text":
			tmpl += `<input type="text" name="` + q.ID + `" ` + isRequired(q.Required) + `>`
		case "textarea":
			tmpl += `<textarea name="` + q.ID + `" rows="4" ` + isRequired(q.Required) + `></textarea>`
		case "radio":
			tmpl += `<div class="radio-group">`
			for _, opt := range q.Options {
				tmpl += `<div class="radio-option"><input type="radio" name="` + q.ID + `" value="` + opt + `"> ` + opt + `</div>`
			}
			tmpl += `</div>`
		case "checkbox":
			tmpl += `<div class="checkbox-group">`
			for _, opt := range q.Options {
				tmpl += `<div class="checkbox-option"><input type="checkbox" name="` + q.ID + `" value="` + opt + `"> ` + opt + `</div>`
			}
			tmpl += `</div>`
		}
		
		tmpl += `</div>`
	}
	
	tmpl += `
            <hr>
            <button type="submit">◈ SUBMIT RESPONSE</button>
        </form>
        
        <a href="/" class="back-link">← Back to Home</a>
    </div>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(tmpl))
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/survey", http.StatusSeeOther)
		return
	}
	
	// Parse form
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}
	
	// Create response
	response := Response{
		ID:        generateID(),
		Timestamp: time.Now(),
		Answers:   make(map[string]string),
	}
	
	// Collect answers
	for _, q := range currentSurvey.Questions {
		if q.Type == "checkbox" {
			// Handle checkbox (multiple values)
			values := r.Form[q.ID]
			response.Answers[q.ID] = strings.Join(values, ", ")
		} else {
			response.Answers[q.ID] = r.FormValue(q.ID)
		}
	}
	
	// Store response
	responses = append(responses, response)
	
	// Redirect to thank you page
	thankYouHTML := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Thank You • BonoboLab</title>
    <style>
        body {
            background: #050508;
            color: #f0f0f2;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            display: flex;
            align-items: center;
            justify-content: center;
            min-height: 100vh;
            margin: 0;
            padding: 2rem;
        }
        .container {
            max-width: 500px;
            text-align: center;
            background: #0a0a0f;
            padding: 3rem;
            border-radius: 12px;
            border: 1px solid rgba(240,240,242,0.06);
        }
        .glyph {
            font-size: 3rem;
            color: #8b7ec8;
            margin-bottom: 1rem;
        }
        h1 {
            color: #d4a574;
            font-weight: 200;
            margin-bottom: 1rem;
        }
        p {
            color: rgba(240,240,242,0.7);
            margin-bottom: 2rem;
        }
        .btn {
            display: inline-block;
            background: #e07a5f;
            color: #050508;
            text-decoration: none;
            padding: 0.8rem 2rem;
            border-radius: 4px;
            margin: 0 0.5rem;
        }
        .btn-outline {
            background: transparent;
            border: 1px solid #8b7ec8;
            color: #8b7ec8;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="glyph">✦ ◈ ⬡</div>
        <h1>THANK YOU!</h1>
        <p>Your response has been recorded. Your input helps shape the future of creative collaboration.</p>
        <div>
            <a href="/" class="btn">◈ HOME</a>
            <a href="/responses" class="btn btn-outline">⬡ RESULTS</a>
        </div>
    </div>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(thankYouHTML))
}

func responsesHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Survey Results • BonoboLab</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            background: #050508;
            color: #f0f0f2;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            padding: 2rem;
        }
        
        .container {
            max-width: 1000px;
            margin: 0 auto;
            background: #0a0a0f;
            border-radius: 12px;
            border: 1px solid rgba(240,240,242,0.06);
            padding: 2rem;
        }
        
        h1 {
            color: #d4a574;
            font-weight: 200;
            letter-spacing: 0.1em;
            margin-bottom: 1rem;
            text-align: center;
        }
        
        .glyph-header {
            text-align: center;
            font-size: 1.5rem;
            color: #8b7ec8;
            margin-bottom: 2rem;
        }
        
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 1rem;
            margin-bottom: 2rem;
        }
        
        .stat-card {
            background: #12121a;
            padding: 1.5rem;
            border-radius: 8px;
            text-align: center;
        }
        
        .stat-value {
            font-size: 2rem;
            color: #e07a5f;
            font-weight: 600;
        }
        
        .stat-label {
            color: rgba(240,240,242,0.6);
            margin-top: 0.5rem;
        }
        
        table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 2rem;
        }
        
        th {
            text-align: left;
            padding: 1rem;
            background: #12121a;
            color: #7ba38f;
            font-weight: 400;
        }
        
        td {
            padding: 1rem;
            border-bottom: 1px solid rgba(240,240,242,0.06);
        }
        
        .back-link {
            display: inline-block;
            margin-top: 2rem;
            color: #7ba38f;
            text-decoration: none;
        }
        
        .back-link:hover {
            color: #d4a574;
        }
        
        .empty-state {
            text-align: center;
            padding: 3rem;
            color: rgba(240,240,242,0.4);
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="glyph-header">◈ ⬡ △ ⟁ ◉ ✦</div>
        <h1>✦ SURVEY RESULTS</h1>
        
        <div class="stats-grid">
            <div class="stat-card">
                <div class="stat-value">` + getResponseCount() + `</div>
                <div class="stat-label">Total Responses</div>
            </div>
            <div class="stat-card">
                <div class="stat-value">` + getUniqueRespondents() + `</div>
                <div class="stat-label">Unique Respondents</div>
            </div>
            <div class="stat-card">
                <div class="stat-value">` + getLastSubmission() + `</div>
                <div class="stat-label">Last Submission</div>
            </div>
        </div>
        
        <table>
            <thead>
                <tr>
                    <th>Time</th>
                    <th>Discipline</th>
                    <th>Collaboration Style</th>
                </tr>
            </thead>
            <tbody>
`
	
	if len(responses) == 0 {
		html += `<tr><td colspan="3" class="empty-state">No responses yet. Be the first!</td></tr>`
	} else {
		for i := len(responses) - 1; i >= 0 && i > len(responses)-6; i-- {
			r := responses[i]
			html += `<tr>
                <td>` + r.Timestamp.Format("2006-01-02 15:04") + `</td>
                <td>` + r.Answers["q1"] + `</td>
                <td>` + r.Answers["q2"] + `</td>
            </tr>`
		}
	}
	
	html += `
            </tbody>
        </table>
        
        <div style="text-align: center; margin-top: 2rem;">
            <a href="/api/responses" target="_blank" class="btn" style="background:#8b7ec8; text-decoration:none; padding:0.8rem 2rem; color:#050508; border-radius:4px;">⬡ VIEW API DATA</a>
        </div>
        
        <a href="/" class="back-link">← Back to Home</a>
    </div>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func apiResponsesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	json := `{
		"survey": "BonoboLab Community Survey",
		"total_responses": ` + getResponseCount() + `,
		"responses": [`
	
	for i, resp := range responses {
		json += `{
			"id": "` + resp.ID + `",
			"timestamp": "` + resp.Timestamp.Format(time.RFC3339) + `",
			"answers": {`
		
		first := true
		for q, a := range resp.Answers {
			if !first {
				json += `,`
			}
			json += `"` + q + `":"` + a + `"`
			first = false
		}
		
		json += `}}`
		if i < len(responses)-1 {
			json += `,`
		}
	}
	
	json += `]}`
	
	w.Write([]byte(json))
}

// Helper functions
func isRequired(required bool) string {
	if required {
		return "required"
	}
	return ""
}

func getResponseCount() string {
	return string(rune(len(responses) + '0'))
}

func getUniqueRespondents() string {
	// Simple implementation - in real app, track unique users
	if len(responses) > 0 {
		return string(rune(len(responses) + '0'))
	}
	return "0"
}

func getLastSubmission() string {
	if len(responses) == 0 {
		return "No submissions"
	}
	return responses[len(responses)-1].Timestamp.Format("2006-01-02")
}

func generateID() string {
	return time.Now().Format("20060102150405")
}
