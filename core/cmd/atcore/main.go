// atcore：常驻的确定性计算服务。
//
// 协议：stdin 一行一个 JSON 请求，stdout 一行一个 JSON 结果。
//
//	{"id":"1","op":"csv.summary","path":"D:/x.csv","group_by":"warehouse"}
//	{"id":"1","ok":true,"report":{...}}
//
// 只做「输入确定、输出确定」的活。这里不调模型、不碰网络、不写文件。
// 好处很具体：这部分能被单独压测、单独测等价性，坏掉也不会污染 Agent 逻辑。
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"agentteam/core/internal/csvsum"
)

type request struct {
	ID      string `json:"id"`
	Op      string `json:"op"`
	Path    string `json:"path"`
	GroupBy string `json:"group_by"`
	Sample  int    `json:"sample"`
}

type response struct {
	ID     string          `json:"id"`
	OK     bool            `json:"ok"`
	Report *csvsum.Report  `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for in.Scan() {
		line := in.Bytes()
		if len(line) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			writeJSON(out, response{OK: false, Error: "请求不是合法 JSON：" + err.Error()})
			continue
		}
		switch req.Op {
		case "ping":
			writeJSON(out, response{ID: req.ID, OK: true})
		case "csv.summary":
			report, err := csvsum.Summary(req.Path, req.GroupBy, req.Sample)
			if err != nil {
				writeJSON(out, response{ID: req.ID, OK: false, Error: err.Error()})
				continue
			}
			writeJSON(out, response{ID: req.ID, OK: true, Report: report})
		default:
			writeJSON(out, response{ID: req.ID, OK: false, Error: "未知操作：" + req.Op})
		}
	}
}

func writeJSON(out *bufio.Writer, value response) {
	body, err := json.Marshal(value)
	if err != nil {
		fmt.Fprintln(os.Stderr, "序列化失败：", err)
		return
	}
	out.Write(body)
	out.WriteByte('\n')
	out.Flush()
}
