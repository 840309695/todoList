package main

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	todov1 "todoapp/server/gen/proto/todo/v1"
)

func TestAddTask(t *testing.T) {
	store := newTodoStore()
	server := &todoServiceServer{store: store}

	tests := []struct {
		name    string
		text    string
		wantErr bool
	}{
		{
			name:    "valid task",
			text:    "Test task",
			wantErr: false,
		},
		{
			name:    "empty text",
			text:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := connect.NewRequest(&todov1.AddTaskRequest{
				Text: tt.text,
			})

			resp, err := server.AddTask(context.Background(), req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddTask() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("AddTask() unexpected error: %v", err)
				return
			}

			if resp.Msg.Task.Text != tt.text {
				t.Errorf("AddTask() task text = %v, want %v", resp.Msg.Task.Text, tt.text)
			}

			if resp.Msg.Task.Id == "" {
				t.Errorf("AddTask() task ID should not be empty")
			}

			if resp.Msg.Task.Completed != false {
				t.Errorf("AddTask() task completed = %v, want false", resp.Msg.Task.Completed)
			}
		})
	}
}

func TestGetTasks(t *testing.T) {
	store := newTodoStore()
	server := &todoServiceServer{store: store}

	// 添加一些测试任务
	addReq1 := connect.NewRequest(&todov1.AddTaskRequest{Text: "Task 1"})
	addReq2 := connect.NewRequest(&todov1.AddTaskRequest{Text: "Task 2"})

	_, err := server.AddTask(context.Background(), addReq1)
	if err != nil {
		t.Fatalf("Failed to add task 1: %v", err)
	}

	_, err = server.AddTask(context.Background(), addReq2)
	if err != nil {
		t.Fatalf("Failed to add task 2: %v", err)
	}

	// 测试获取任务
	getReq := connect.NewRequest(&todov1.GetTasksRequest{})
	resp, err := server.GetTasks(context.Background(), getReq)

	if err != nil {
		t.Errorf("GetTasks() unexpected error: %v", err)
		return
	}

	if len(resp.Msg.Tasks) != 2 {
		t.Errorf("GetTasks() returned %d tasks, want 2", len(resp.Msg.Tasks))
	}

	// 验证任务内容
	taskTexts := make(map[string]bool)
	for _, task := range resp.Msg.Tasks {
		taskTexts[task.Text] = true
	}

	if !taskTexts["Task 1"] {
		t.Errorf("GetTasks() missing 'Task 1'")
	}

	if !taskTexts["Task 2"] {
		t.Errorf("GetTasks() missing 'Task 2'")
	}
}

func TestDeleteTask(t *testing.T) {
	store := newTodoStore()
	server := &todoServiceServer{store: store}

	// 先添加一个任务
	addReq := connect.NewRequest(&todov1.AddTaskRequest{Text: "Test task"})
	addResp, err := server.AddTask(context.Background(), addReq)
	if err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}

	taskId := addResp.Msg.Task.Id

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{
			name:    "valid delete",
			id:      taskId,
			wantErr: false,
		},
		{
			name:    "empty id",
			id:      "",
			wantErr: true,
		},
		{
			name:    "non-existent id",
			id:      "non-existent",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := connect.NewRequest(&todov1.DeleteTaskRequest{
				Id: tt.id,
			})

			resp, err := server.DeleteTask(context.Background(), req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteTask() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("DeleteTask() unexpected error: %v", err)
				return
			}

			if !resp.Msg.Success {
				t.Errorf("DeleteTask() success = false, want true")
			}

			// 验证任务确实被删除了
			getReq := connect.NewRequest(&todov1.GetTasksRequest{})
			getResp, err := server.GetTasks(context.Background(), getReq)
			if err != nil {
				t.Errorf("GetTasks() after delete failed: %v", err)
				return
			}

			for _, task := range getResp.Msg.Tasks {
				if task.Id == tt.id {
					t.Errorf("DeleteTask() task still exists after deletion")
				}
			}
		})
	}
}

func TestConcurrentOperations(t *testing.T) {
	store := newTodoStore()
	server := &todoServiceServer{store: store}

	// 并发添加任务
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			req := connect.NewRequest(&todov1.AddTaskRequest{
				Text: fmt.Sprintf("Task %d", i),
			})
			_, err := server.AddTask(context.Background(), req)
			if err != nil {
				t.Errorf("Concurrent AddTask() failed: %v", err)
			}
			done <- true
		}(i)
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}

	// 验证所有任务都被添加
	getReq := connect.NewRequest(&todov1.GetTasksRequest{})
	resp, err := server.GetTasks(context.Background(), getReq)
	if err != nil {
		t.Errorf("GetTasks() after concurrent adds failed: %v", err)
		return
	}

	if len(resp.Msg.Tasks) != 10 {
		t.Errorf("Concurrent operations resulted in %d tasks, want 10", len(resp.Msg.Tasks))
	}
}