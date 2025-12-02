package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
)

// =================================================================================
// ⚙️ ส่วนตั้งค่า (CONFIG) - แก้ไขข้อมูลของคุณตรงนี้
// =================================================================================

// 👇 1. ใส่ Token ของ DISCORD ตรงนี้
const DiscordToken = ""

// 👇 2. ใส่ Token ของ GEMINI ตรงนี้
const GeminiApiKey = ""

// 👇 3. เลขห้องแชทที่จะให้บอทไปทักทาย (Channel ID)
const LogChannelID = ""

// ชื่อไฟล์ Log
var LogFileName string

// =================================================================================

type GeminiRequest struct {
	Contents []struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"contents"`
}

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

const (
	StateIdle              = 0
	StateWaitingCategory   = 1
	StateWaitingLanguage   = 2
	StateWaitingDifficulty = 3
	StateWaitingMode       = 4
	StateWaitingCount      = 5
	StateWaitingAnswer     = 6
)

type UserSession struct {
	Username        string
	State           int
	Category        string
	Language        string
	Difficulty      string
	ExamMode        string
	CorrectAnswer   string
	Explanation     string
	CodingProblem   string
	TotalQuestions  int
	CurrentQuestion int
	Score           int
}

var sessions = make(map[string]*UserSession)

func main() {
	rand.Seed(time.Now().UnixNano())

	timestamp := time.Now().Format("2006-01-02_15-04-05")
	LogFileName = fmt.Sprintf("exam_log_%s.csv", timestamp)
	initLogFile()

	dg, err := discordgo.New("Bot " + DiscordToken)
	if err != nil {
		log.Println("Error creating session:", err)
		return
	}

	dg.AddHandler(messageCreate)
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	err = dg.Open()
	if err != nil {
		log.Println("Error opening connection:", err)
		return
	}

	log.Println("---------------------------------------")
	log.Printf("🤖 Exam Bot (Final v4) is Online! Log: %s\n", LogFileName)
	log.Println("---------------------------------------")

	if LogChannelID != "" && len(LogChannelID) > 10 {
		dg.ChannelMessageSend(LogChannelID, "🎓 **ระบบพร้อมใช้งาน!** (Logic ตรวจโค้ดแม่นยำ + เฉลยไทยชัดเจน 🇹🇭) พิมพ์ `!exam` ลุยเลย!")
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	if LogChannelID != "" && len(LogChannelID) > 10 {
		dg.ChannelMessageSend(LogChannelID, "💤 **ปิดระบบชั่วคราว...**")
		time.Sleep(1 * time.Second)
	}

	dg.Close()
	log.Println("Bot Closed.")
}

func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	userID := m.Author.ID
	username := m.Author.Username

	if sessions[userID] == nil {
		sessions[userID] = &UserSession{State: StateIdle, Username: username}
	}
	user := sessions[userID]

	log.Printf("[MSG] %s: %s (State: %d)\n", username, m.Content, user.State)

	if m.Content == "!ยกเลิก" {
		saveLogToCSV(username, "CANCEL", "User cancelled")
		s.ChannelMessageSend(m.ChannelID, "🛑 ยกเลิกเรียบร้อย")
		user.State = StateIdle
		return
	}

	switch user.State {

	case StateIdle:
		if m.Content == "!exam" || m.Content == "!quiz" {
			saveLogToCSV(username, "START", "User opened menu")
			msg := "🎓 **ยินดีต้อนรับสู่สนามสอบจำลอง!** เลือกหมวดวิชา:\n\n" +
				"💻 **สาย Dev**\n" +
				"`1` = Frontend\n`2` = Database\n`3` = Algorithm\n`4` = Math\n`5` = Full Stack\n" +
				"📚 **สาย English**\n" +
				"`6` = TOEIC\n`7` = A-LEVEL"
			s.ChannelMessageSend(m.ChannelID, msg)
			user.State = StateWaitingCategory
		}

	case StateWaitingCategory:
		choice := strings.TrimSpace(m.Content)
		switch choice {
		case "1":
			user.Category = "Frontend"
		case "2":
			user.Category = "Database"
		case "3":
			user.Category = "Algorithm"
		case "4":
			user.Category = "Math/Logic"
		case "5":
			user.Category = "FullStack"
		case "6":
			user.Category = "TOEIC"
		case "7":
			user.Category = "A-LEVEL"
		default:
			s.ChannelMessageSend(m.ChannelID, "⚠️ เลือก `1`-`7` ครับ")
			return
		}
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("👌 หมวด **%s**\n🌍 **เลือกภาษาเฉลย?**\n`1` = 🇹🇭 ไทย\n`2` = 🇺🇸 อังกฤษ", user.Category))
		user.State = StateWaitingLanguage

	case StateWaitingLanguage:
		choice := strings.TrimSpace(m.Content)
		if choice == "1" {
			user.Language = "Thai"
			s.ChannelMessageSend(m.ChannelID, "🇹🇭 **ภาษาไทย**")
		} else if choice == "2" {
			user.Language = "English"
			s.ChannelMessageSend(m.ChannelID, "🇺🇸 **English**")
		} else {
			s.ChannelMessageSend(m.ChannelID, "⚠️ พิมพ์ `1` หรือ `2` ครับ")
			return
		}
		s.ChannelMessageSend(m.ChannelID, "🔥 **เลือกความยาก:**\n`1` = ง่าย\n`2` = กลาง\n`3` = ยาก")
		user.State = StateWaitingDifficulty

	case StateWaitingDifficulty:
		choice := strings.TrimSpace(m.Content)
		if choice == "1" {
			user.Difficulty = "Easy"
		} else if choice == "2" {
			user.Difficulty = "Medium"
		} else if choice == "3" {
			user.Difficulty = "Hard"
		} else {
			s.ChannelMessageSend(m.ChannelID, "⚠️ พิมพ์ `1`-`3` ครับ")
			return
		}

		// 🔥 Logic: ถ้าเป็นวิชาภาษาอังกฤษ ข้ามไปโหมด Choice เลย
		if user.Category == "TOEIC" || user.Category == "A-LEVEL" {
			user.ExamMode = "CHOICE"
			s.ChannelMessageSend(m.ChannelID, "📚 **หมวดภาษาอังกฤษ: สอบแบบกากบาท (Multiple Choice)**")
			s.ChannelMessageSend(m.ChannelID, "🔢 **จะสอบกี่ข้อดีครับ?**")
			user.State = StateWaitingCount
		} else {
			s.ChannelMessageSend(m.ChannelID, "🎮 **เลือกรูปแบบการสอบ:**\n`1` = 🔘 กากบาท (Multiple Choice)\n`2` = 💻 เขียนโค้ด/เขียนตอบ (Coding/Writing)")
			user.State = StateWaitingMode
		}

	case StateWaitingMode:
		choice := strings.TrimSpace(m.Content)
		if choice == "1" {
			user.ExamMode = "CHOICE"
			s.ChannelMessageSend(m.ChannelID, "🔘 จัดไป! **Multiple Choice**")
		} else if choice == "2" {
			user.ExamMode = "CODE"
			s.ChannelMessageSend(m.ChannelID, "💻 จัดไป! **Coding Mode**")
		} else {
			s.ChannelMessageSend(m.ChannelID, "⚠️ พิมพ์ `1` หรือ `2` ครับ")
			return
		}
		s.ChannelMessageSend(m.ChannelID, "🔢 **จะสอบกี่ข้อดีครับ?**")
		user.State = StateWaitingCount

	case StateWaitingCount:
		count, err := strconv.Atoi(strings.TrimSpace(m.Content))
		if err != nil || count <= 0 {
			s.ChannelMessageSend(m.ChannelID, "⚠️ พิมพ์ตัวเลขครับ")
			return
		}
		user.TotalQuestions = count
		user.CurrentQuestion = 1
		user.Score = 0

		saveLogToCSV(username, "EXAM_START", fmt.Sprintf("Mode: %s, Q: %d", user.ExamMode, count))
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("🚀 **เริ่มสอบ!** %s (%s) จำนวน %d ข้อ", user.Category, user.ExamMode, user.TotalQuestions))
		s.ChannelMessageSend(m.ChannelID, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		if user.ExamMode == "CODE" {
			go generateCodingProblem(s, m.ChannelID, user)
		} else {
			go generateChoiceExam(s, m.ChannelID, user)
		}

	case StateWaitingAnswer:
		userAnswer := strings.TrimSpace(m.Content)

		if user.ExamMode == "CODE" {
			s.ChannelMessageSend(m.ChannelID, "⏳ **กำลังตรวจคำตอบ...**")
			go gradeCodingAnswer(s, m.ChannelID, userAnswer, user)
			return
		}

		userAnswer = strings.TrimPrefix(userAnswer, "!ตอบ ")
		userAnswer = strings.ToUpper(userAnswer)
		validChoices := "ABCD"

		if len(userAnswer) == 1 && strings.Contains(validChoices, userAnswer) {
			resultMsg := ""
			explanationMsg := ""
			status := "WRONG"

			if user.Explanation != "" {
				explanationMsg = "\n\n> 📖 **เฉลยละเอียด:**\n> " + user.Explanation
			}

			if userAnswer == user.CorrectAnswer {
				user.Score++
				status = "CORRECT"
				resultMsg = "✅ **ถูกต้อง!** 🎉" + explanationMsg
			} else {
				resultMsg = "❌ **ผิดครับ!** (ตอบ " + userAnswer + ")\n👉 **ข้อที่ถูกคือ:** `" + user.CorrectAnswer + "`" + explanationMsg
			}

			saveLogToCSV(username, "ANSWER_CHOICE", fmt.Sprintf("Q%d Result: %s", user.CurrentQuestion, status))

			if len(resultMsg) > 1900 {
				chunks := splitText(resultMsg, 1900)
				for _, chunk := range chunks {
					s.ChannelMessageSend(m.ChannelID, chunk)
				}
			} else {
				s.ChannelMessageSend(m.ChannelID, resultMsg)
			}

			nextQuestionOrFinish(s, m.ChannelID, user)
		}
	}
}

func generateChoiceExam(s *discordgo.Session, channelID string, user *UserSession) {
	startTime := time.Now()
	msg, _ := s.ChannelMessageSend(channelID, fmt.Sprintf("📝 **ข้อที่ %d / %d** (AI กำลังประมวลผล...)", user.CurrentQuestion, user.TotalQuestions))

	langInstruction := "in English"
	explanationLang := "English"

	// 🔥 Logic ภาษา: ถ้าเป็น TOEIC/A-LEVEL + เลือกไทย -> โจทย์ Eng / เฉลย Thai
	if user.Category == "TOEIC" || user.Category == "A-LEVEL" {
		if user.Language == "Thai" {
			langInstruction = "The Question MUST be in English. But the Explanation MUST be in Thai."
			explanationLang = "Thai"
		} else {
			langInstruction = "Everything in English."
			explanationLang = "English"
		}
	} else {
		// Coding ปกติ
		if user.Language == "Thai" {
			langInstruction = "Question/Explanation in Thai. Keep choices A, B, C, D."
			explanationLang = "Thai"
		} else {
			langInstruction = "in English language."
			explanationLang = "English"
		}
	}

	diffInst := "Medium difficulty"
	if user.Difficulty == "Hard" {
		diffInst = "HARD difficulty, complex question."
	}

	contextPrompt := "General Question"
	if strings.Contains(user.Category, "Database") {
		contextPrompt = "Database SQL Question"
	}
	if strings.Contains(user.Category, "Algorithm") {
		contextPrompt = "Algorithm Logic Question"
	}
	if strings.Contains(user.Category, "TOEIC") {
		contextPrompt = "TOEIC Reading/Grammar"
	}

	prompt := fmt.Sprintf("%s\nTopic: %s\nDifficulty: %s\nQuestion No: %d\nFormat: Multiple Choice (A,B,C,D)\nLanguage: %s\n----\nOUTPUT FORMAT:\n1. Question & Choices\n2. |||SPLIT|||\n3. ANSWER: X\n4. EXPLANATION: [Start explanation immediately. Explain in %s]",
		contextPrompt, user.Category, diffInst, user.CurrentQuestion, langInstruction, explanationLang)

	resp := callGemini(prompt)
	duration := time.Since(startTime)

	s.ChannelMessageEdit(channelID, msg.ID, fmt.Sprintf("📝 **ข้อที่ %d / %d** (✅ %.2fs)", user.CurrentQuestion, user.TotalQuestions, duration.Seconds()))

	parts := strings.Split(resp, "|||SPLIT|||")
	questionPart := strings.TrimSpace(parts[0])

	questionPart = strings.TrimSuffix(questionPart, strconv.Itoa(user.CurrentQuestion+1)+".")
	questionPart = strings.TrimSuffix(questionPart, strconv.Itoa(user.CurrentQuestion+1))

	hiddenPart := ""
	if len(parts) > 1 {
		hiddenPart = parts[1]
	}

	if strings.Contains(hiddenPart, "ANSWER: A") {
		user.CorrectAnswer = "A"
	}
	if strings.Contains(hiddenPart, "ANSWER: B") {
		user.CorrectAnswer = "B"
	}
	if strings.Contains(hiddenPart, "ANSWER: C") {
		user.CorrectAnswer = "C"
	}
	if strings.Contains(hiddenPart, "ANSWER: D") {
		user.CorrectAnswer = "D"
	}

	lines := strings.Split(hiddenPart, "\n")
	for _, line := range lines {
		if strings.Contains(line, "EXPLANATION:") {
			user.Explanation = strings.Replace(line, "EXPLANATION:", "", 1)
		}
	}
	if user.Explanation == "" {
		user.Explanation = strings.TrimSpace(hiddenPart)
		user.Explanation = strings.ReplaceAll(user.Explanation, "ANSWER: "+user.CorrectAnswer, "")
	}

	// 🔥 Cleaner: ล้างเลขขยะ "1.", "2.", "3." ออกจากเฉลย
	cleaningPrefixes := []string{"1.", "2.", "3.", "4.", "5.", "Answer:", "Explanation:", "คำตอบ:", "เฉลย:", "ข้อ", "ANSWER: A", "ANSWER: B"}
	for i := 0; i < 5; i++ {
		for _, prefix := range cleaningPrefixes {
			user.Explanation = strings.TrimPrefix(strings.TrimSpace(user.Explanation), prefix)
		}
	}

	finalMsg := questionPart + "\n\n👉 **เลือกคำตอบ: A / B / C / D**"
	if len(finalMsg) > 1900 {
		chunks := splitText(finalMsg, 1900)
		for _, chunk := range chunks {
			s.ChannelMessageSend(channelID, chunk)
		}
	} else {
		s.ChannelMessageSend(channelID, finalMsg)
	}
	user.State = StateWaitingAnswer
}

func generateCodingProblem(s *discordgo.Session, channelID string, user *UserSession) {
	startTime := time.Now()
	msg, _ := s.ChannelMessageSend(channelID, fmt.Sprintf("💻 **ข้อที่ %d / %d** (AI กำลังคิดโจทย์ Coding...)", user.CurrentQuestion, user.TotalQuestions))

	langInstruction := "in English"
	if user.Language == "Thai" {
		langInstruction = "in Thai language"
	}

	prompt := fmt.Sprintf("Create a Programming Coding Challenge.\nDifficulty: %s.\nTopic: %s.\nFormat: Problem Description + Input/Output Examples ONLY. Do NOT show the solution code.\nLanguage: %s.\nAsk user to write code OR provide the answer output.",
		user.Difficulty, user.Category, langInstruction)

	response := callGemini(prompt)
	duration := time.Since(startTime)

	s.ChannelMessageEdit(channelID, msg.ID, fmt.Sprintf("💻 **ข้อที่ %d / %d** (✅ %.2fs)", user.CurrentQuestion, user.TotalQuestions, duration.Seconds()))

	user.CodingProblem = response

	if len(response) > 1900 {
		chunks := splitText(response, 1900)
		for _, chunk := range chunks {
			s.ChannelMessageSend(channelID, chunk)
		}
	} else {
		s.ChannelMessageSend(channelID, response)
	}
	s.ChannelMessageSend(channelID, "\n👉 **พิมพ์โค้ด (Source Code) ส่งมาได้เลยครับ!**")

	user.State = StateWaitingAnswer
}

// 🔥 ฟังก์ชันตรวจโค้ด (แก้ใหม่: บังคับเฉลย Code + ภาษาไทย)
func gradeCodingAnswer(s *discordgo.Session, channelID string, userCode string, user *UserSession) {
	langInstruction := "English"
	if user.Language == "Thai" {
		langInstruction = "Thai Language"
	}

	prompt := fmt.Sprintf("ACT AS A SENIOR CODE REVIEWER.\n"+
		"Original Problem: %s\n\n"+
		"User's Answer: %s\n\n"+
		"TASK:\n"+
		"1. Analyze User's Answer. IT MUST BE CODE.\n"+
		"2. **STRICT RULES:**\n"+
		"   - If user sends just NUMBERS/TEXT matching the Input Example (e.g. '%s'): MARK INCORRECT.\n"+
		"   - If it is valid code logic: MARK CORRECT.\n"+
		"3. **OUTPUT FORMAT:**\n"+
		"   - STATUS: [CORRECT/INCORRECT]\n"+
		"   - SOLUTION: \n```language\n[Best Practice Code]\n```\n"+
		"   - NOTE: [Short explanation in %s only]\n"+
		"4. Do NOT say 'Congratulations' or long compliments.",
		user.CodingProblem, userCode, userCode, langInstruction, langInstruction)

	response := callGemini(prompt)

	isCorrect := strings.Contains(strings.ToUpper(response), "STATUS: CORRECT") || strings.Contains(strings.ToUpper(response), "STATUS:CORRECT")

	if isCorrect {
		user.Score++
		s.ChannelMessageSend(channelID, "✅ **ถูกต้อง! (Correct)** (นี่คือโค้ดตัวอย่าง 👇)")
	} else {
		s.ChannelMessageSend(channelID, "❌ **ยังไม่ถูกครับ (Incorrect)** (เฉลยโค้ดที่ถูก 👇)")
	}

	// ล้างข้อความ status
	cleanResponse := strings.Replace(response, "STATUS: CORRECT", "", 1)
	cleanResponse = strings.Replace(cleanResponse, "STATUS:CORRECT", "", 1)
	cleanResponse = strings.TrimSpace(cleanResponse)

	if len(cleanResponse) > 1900 {
		chunks := splitText(cleanResponse, 1900)
		for _, chunk := range chunks {
			s.ChannelMessageSend(channelID, chunk)
		}
	} else {
		s.ChannelMessageSend(channelID, cleanResponse)
	}

	status := "WRONG"
	if isCorrect {
		status = "CORRECT"
	}
	saveLogToCSV(user.Username, "ANSWER_CODE", fmt.Sprintf("Q%d Result: %s", user.CurrentQuestion, status))

	nextQuestionOrFinish(s, channelID, user)
}

func nextQuestionOrFinish(s *discordgo.Session, channelID string, user *UserSession) {
	if user.CurrentQuestion < user.TotalQuestions {
		user.CurrentQuestion++
		time.Sleep(2 * time.Second)
		s.ChannelMessageSend(channelID, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		if user.ExamMode == "CODE" {
			go generateCodingProblem(s, channelID, user)
		} else {
			go generateChoiceExam(s, channelID, user)
		}
	} else {
		saveLogToCSV(user.Username, "EXAM_FINISH", fmt.Sprintf("Score: %d/%d Mode: %s", user.Score, user.TotalQuestions, user.ExamMode))
		summary := fmt.Sprintf("\n\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n🏁 **จบการสอบ!**\n📊 คะแนนรวม: **%d / %d**\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━", user.Score, user.TotalQuestions)
		s.ChannelMessageSend(channelID, summary)
		user.State = StateIdle
	}
}

func callGemini(promptText string) string {
	cleanKey := strings.TrimSpace(GeminiApiKey)
	reqBody := GeminiRequest{}
	reqBody.Contents = append(reqBody.Contents, struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	}{
		Parts: []struct {
			Text string `json:"text"`
		}{{Text: promptText}},
	})
	jsonValue, _ := json.Marshal(reqBody)
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent?key=" + cleanKey
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonValue))
	if err != nil {
		return "Error Network"
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var geminiResp GeminiResponse
	json.Unmarshal(body, &geminiResp)
	if len(geminiResp.Candidates) > 0 {
		return geminiResp.Candidates[0].Content.Parts[0].Text
	}
	return "Error AI Response"
}

func splitText(text string, limit int) []string {
	var chunks []string
	runes := []rune(text)
	if len(runes) == 0 {
		return []string{""}
	}
	for i := 0; i < len(runes); i += limit {
		nn := i + limit
		if nn > len(runes) {
			nn = len(runes)
		}
		chunks = append(chunks, string(runes[i:nn]))
	}
	return chunks
}

func initLogFile() {
	f, err := os.Create(LogFileName)
	if err != nil {
		log.Println("Log Error:", err)
		return
	}
	defer f.Close()
	f.WriteString("\xEF\xBB\xBFTimestamp,Username,Action,Details\n")
}

func saveLogToCSV(username, action, details string) {
	f, err := os.OpenFile(LogFileName, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		initLogFile()
		f, _ = os.OpenFile(LogFileName, os.O_APPEND|os.O_WRONLY, 0644)
	}
	defer f.Close()
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	cleanDetails := strings.ReplaceAll(details, ",", " ")
	cleanDetails = strings.ReplaceAll(cleanDetails, "\n", " ")
	fmt.Fprintf(f, "%s,%s,%s,%s\n", timestamp, username, action, cleanDetails)
}
