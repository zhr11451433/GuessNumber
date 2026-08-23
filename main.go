package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	easy   int = 10
	medium int = 5
	hard   int = 3
)

//go:embed index.html
var pageHTML string

const scoreFile = "highscore.json"

type Game struct {
	Target     int
	Chances    int
	Attempts   int
	Start      time.Time
	Difficulty string
	Won        bool
	Over       bool
}
type pageData struct {
	Playing  bool
	Message  string
	Chances  int
	Attempts int
	Best     int
	GameOver bool
}

var (
	mu    sync.Mutex
	games = map[string]*Game{}
)

func getRoundNumber() int {
	return rand.Intn(100) + 1
}

// 读取文件，文件不存在就是没有记录
func loadScores() map[string]int {
	scores := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	data, err := os.ReadFile(scoreFile)
	if err == nil {
		_ = json.Unmarshal(data, &scores) //json->map
	}
	return scores
}

// 写入
func saveScores(scores map[string]int) {
	data, _ := json.MarshalIndent(scores, "", " ")
	_ = os.WriteFile(scoreFile, data, 0644)
}

func handleIndex(c *gin.Context) {
	//看"纸条"，决定走哪条路
	if id, err := c.Cookie("game"); err == nil {
		//上锁
		mu.Lock()
		g, ok := games[id]
		mu.Unlock()
		if ok {
			c.HTML(http.StatusOK, "index.html", pageData{
				Playing:  true,
				Chances:  g.Chances,
				Attempts: g.Attempts,
				Best:     loadScores()[g.Difficulty],
				GameOver: g.Over,
				Message:  "猜一个1-100的数字",
			})
			return
		}
	}
	c.HTML(http.StatusOK, "index.html", pageData{})
}

func handleStart(c *gin.Context) {
	difficulty := c.Request.FormValue("difficulty")
	var chances int
	switch difficulty {
	case "easy":
		chances = easy
	case "medium":
		chances = medium
	case "hard":
		chances = hard
	}
	// 生成唯一编号，如 g280286
	id := "g" + fmt.Sprint(rand.Intn(1000000))
	mu.Lock()
	//games 是个 map，每个玩家一局，id 是这局的编号。你和朋友同时玩，你的 g280286 和他的 g445123 互不干扰
	games[id] = &Game{
		Target:     getRoundNumber(),
		Chances:    chances,
		Start:      time.Now(),
		Difficulty: difficulty,
	}
	mu.Unlock()
	//上一步我们创建了游戏，但服务器还不知道下次谁来。这一步把游戏编号写进 cookie：
	c.SetCookie("game", id, 0, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}

func handleGuess(c *gin.Context) {
	id, err := c.Cookie("game")
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}
	mu.Lock()
	g, ok := games[id]
	mu.Unlock()
	if !ok {
		c.Redirect(http.StatusFound, "/")
		return
	}
	guess, _ := strconv.Atoi(c.PostForm("guess"))

	g.Attempts++
	msg := ""
	switch {
	case guess > g.Target:
		msg = "太高了！正确答案更小。"
		g.Chances--
	case guess < g.Target:
		msg = "太低了！正确答案更大。"
		g.Chances--
	default:
		elapsed := time.Since(g.Start).Round(time.Second)
		scores := loadScores()
		if scores[g.Difficulty] == 0 || g.Attempts < scores[g.Difficulty] {
			scores[g.Difficulty] = g.Attempts
			saveScores(scores)
			msg = fmt.Sprintf("🎉 猜对了！用了 %d 次，用时 %v —— 新纪录！", g.Attempts, elapsed)
		} else {
			msg = fmt.Sprintf("🎉 猜对了！用了 %d 次，用时 %v", g.Attempts, elapsed)
		}
		g.Won = true
		g.Over = true
	}

	if !g.Won && g.Chances <= 0 {
		msg = fmt.Sprintf("你输了！正确答案是 %d", g.Target)
		g.Over = true
	}
	c.HTML(http.StatusOK, "index.html", pageData{Playing: true, Message: msg, Chances: g.Chances, Attempts: g.Attempts, Best: loadScores()[g.Difficulty], GameOver: g.Over})

}

func handleRestart(c *gin.Context) {
	c.SetCookie("game", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}

func main() {
	r := gin.Default()
	// Gin 要渲染模板，必须先登记
	r.SetHTMLTemplate(template.Must(template.New("index.html").Parse(pageHTML)))
	r.GET("/", handleIndex)
	r.POST("/start", handleStart)
	r.POST("/guess", handleGuess)
	r.GET("/restart", handleRestart)
	fmt.Println("打开浏览器访问 http://localhost:8080 （按 Ctrl+C 停止）")
	_ = r.Run(":8080")
}
