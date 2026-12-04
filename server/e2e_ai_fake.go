//go:build e2e

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
)

type e2eFakeAI struct {
	lastHistory []DialogueMessage
	mu          sync.Mutex
	failed      bool
	failFirst   bool
	empty       bool
}

func (ai *e2eFakeAI) Transcribe(context.Context, []byte) (string, error) {
	ai.mu.Lock()
	defer ai.mu.Unlock()
	if ai.failFirst && !ai.failed {
		ai.failed = true
		return "", errors.New("temporary upstream failure")
	}
	if ai.empty {
		return "", nil
	}
	return "I like to practice English", nil
}

func (ai *e2eFakeAI) Reply(_ context.Context, history []DialogueMessage, _ string) (string, error) {
	ai.lastHistory = append([]DialogueMessage(nil), history...)
	if len(history) == 2 &&
		history[0].Role == "user" && history[0].Text == "I like to practice English" &&
		history[1].Role == "buddy" && history[1].Text == "That sounds great!" {
		return "I remember your English practice.", nil
	}
	return "That sounds great!", nil
}

func (ai *e2eFakeAI) turnHistory() string {
	data, _ := json.Marshal(ai.lastHistory)
	return string(data)
}

func e2eAI() TurnAI {
	return &e2eFakeAI{failFirst: os.Getenv("BUDDY_E2E_FAIL_FIRST") == "1", empty: os.Getenv("BUDDY_E2E_EMPTY_TRANSCRIPT") == "1"}
}
