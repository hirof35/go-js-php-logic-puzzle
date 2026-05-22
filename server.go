// server.go (確実開通版)
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket" // 👈 業界標準ライブラリを導入
)

type StageResponse struct {
	StageID   int       `json:"stage_id"`
	Name      string    `json:"name"`
	LogicData LogicRule `json:"logic_data"`
}

type LogicRule struct {
	GateType string `json:"gate_type"`
	Input1   string `json:"input_1"`
	Input2   string `json:"input_2"`
}

type PuzzleState struct {
	StageID   int    `json:"stageId"`
	StageName string `json:"stageName"`
	GateType  string `json:"gateType"`
	InputA    bool   `json:"inputA"`
	InputB    bool   `json:"inputB"`
	Output    bool   `json:"output"`
}

type Server struct {
	sync.Mutex
	clients     map[*websocket.Conn]bool // 👈 接続管理をgorillaの型に変更
	state       PuzzleState
	currentRule LogicRule
}

type PlayerAction struct {
	Type    string `json:"type"`
	Value   bool   `json:"value"`
	StageID int    `json:"stageId"`
}

// ブラウザからの接続を100%許可する設定
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	srv := &Server{
		clients: make(map[*websocket.Conn]bool),
		state:   PuzzleState{StageID: 1, InputA: false, InputB: false, Output: false},
	}

	if err := srv.fetchStageFromPHP(1); err != nil {
		log.Println("⚠️ PHP APIへの接続に失敗しました。PHPサーバーを先に起動してください:", err)
	}

	// 静的ファイル配信とAPI
	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/ws", srv.handleWebSocket)

	fmt.Println("🚀 ロジックパズルサーバーが起動しました: http://127.0.0.1:8085")
	log.Fatal(http.ListenAndServe(":8085", nil))
}

func (s *Server) fetchStageFromPHP(stageID int) error {
	client := &http.Client{Timeout: 3 * time.Second}
	url := "http://127.0.0.1:8000/mock_api.php?id=" + strconv.Itoa(stageID)

	resp, err := client.Get(url)
	if err != nil { return err }
	defer resp.Body.Close()

	var res StageResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil { return err }

	// ❌ 内部の s.Lock() / s.Unlock() は削除します
	s.currentRule = res.LogicData
	s.state.StageID = res.StageID
	s.state.StageName = res.Name
	s.state.GateType = res.LogicData.GateType
	s.state.InputA = false
	s.state.InputB = false
	s.state.Output = false

	s.evaluateLogic()
	return nil
}
func (s *Server) evaluateLogic() {
	var val1, val2 bool
	if s.currentRule.Input1 == "inputA" { val1 = s.state.InputA } else { val1 = s.state.InputB }
	if s.currentRule.Input2 == "inputA" { val2 = s.state.InputA } else { val2 = s.state.InputB }

	// 🔽 【修正】ゲートのタイプに応じて、最終的な Output を厳密にシミュレートする
	switch s.state.GateType { // s.currentRule.GateType でも可
	case "AND": 
		s.state.Output = val1 && val2
	case "OR":  
		s.state.Output = val1 || val2
	case "AND_NOT": 
		// inputA が ON、かつ、inputB が OFF（NOTによってONになる）のときだけ true
		s.state.Output = s.state.InputA && !s.state.InputB
	default: 
		s.state.Output = false
	}
}

func (s *Server) broadcastState() {
	response, _ := json.Marshal(map[string]interface{}{"type": "UPDATE", "state": s.state})
	for client := range s.clients {
		// ライブラリが安全にフレームをエンコードして送信してくれる
		_ = client.WriteMessage(websocket.TextMessage, response)
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 安全にハンドシェイクを実行してWebSocketにアップグレード
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	s.Lock()
	s.clients[conn] = true
	initialState, _ := json.Marshal(map[string]interface{}{"type": "UPDATE", "state": s.state})
	_ = conn.WriteMessage(websocket.TextMessage, initialState)
	s.Unlock()

	defer func() {
		s.Lock()
		delete(s.clients, conn)
		s.Unlock()
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil { break }

		var action PlayerAction
		if err := json.Unmarshal(message, &action); err == nil {
			if action.Type == "CHANGE_STAGE" {
				// 💡 通信は非同期（ロック外）で行い、サーバー全体の足を引っ張らないようにする
				err := s.fetchStageFromPHP(action.StageID)
				if err != nil {
					log.Println("PHP fetch error:", err)
					continue
				}
				
				// データの反映とブロードキャストだけをロック内で完結させる
				s.Lock()
				s.broadcastState()
				s.Unlock()
			} else {
				// トグルの処理は一瞬なので、そのままロック内で処理
				s.Lock()
				if action.Type == "TOGGLE_A" { s.state.InputA = action.Value }
				if action.Type == "TOGGLE_B" { s.state.InputB = action.Value }
				s.evaluateLogic()
				s.broadcastState()
				s.Unlock()
			}
		}
	}

}