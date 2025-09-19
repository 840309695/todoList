package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"

	"connectrpc.com/connect"
	connectcors "connectrpc.com/cors"
	"github.com/google/uuid"
	"github.com/rs/cors"

	todov1 "todoapp/server/gen/proto/todo/v1"
	todov1connect "todoapp/server/gen/proto/todo/v1/todov1connect"
)


type todoStore struct {
	mu    sync.Mutex  
	tasks []*todov1.Task 
}

//  创建一个新的任务存储实例
func newTodoStore() *todoStore {
	return &todoStore{
		tasks: make([]*todov1.Task, 0),
	}
}

// todoServiceServer 实现了TodoService服务接口
type todoServiceServer struct {
	store *todoStore
	todov1connect.UnimplementedTodoServiceHandler 
}

// AddTask 添加任务的
func (s *todoServiceServer) AddTask(ctx context.Context, req *connect.Request[todov1.AddTaskRequest]) (*connect.Response[todov1.AddTaskResponse], error) {
	text := req.Msg.GetText()
	if text == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("text is required"))
	}
	task := &todov1.Task{
		Id:        uuid.New().String(), 
		Text:      text,             
		Completed: false,             
	}

	s.store.mu.Lock()
	s.store.tasks = append(s.store.tasks, task)
	s.store.mu.Unlock()

	resp := connect.NewResponse(&todov1.AddTaskResponse{
		Task: task,
	})
	return resp, nil
}

// GetTasks 实现获取所有任务的RPC方法
func (s *todoServiceServer) GetTasks(ctx context.Context, req *connect.Request[todov1.GetTasksRequest]) (*connect.Response[todov1.GetTasksResponse], error) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	out := make([]*todov1.Task, len(s.store.tasks))
	copy(out, s.store.tasks)

	resp := connect.NewResponse(&todov1.GetTasksResponse{
		Tasks: out,
	})
	return resp, nil
}

// DeleteTask 实现删除任务的RPC方法
func (s *todoServiceServer) DeleteTask(ctx context.Context, req *connect.Request[todov1.DeleteTaskRequest]) (*connect.Response[todov1.DeleteTaskResponse], error) {
	id := req.Msg.GetId()
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("id is required"))
	}

	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	for i, task := range s.store.tasks {
		if task.Id == id {
			// 删除任务
			s.store.tasks = append(s.store.tasks[:i], s.store.tasks[i+1:]...)
			resp := connect.NewResponse(&todov1.DeleteTaskResponse{
				Success: true,
			})
			return resp, nil
		}
	}

	return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("task with id %s not found", id))
}

// 添加CORS支持的中间件
func withCORS(h http.Handler) http.Handler {
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},          // 允许所有来源
		AllowedMethods:   connectcors.AllowedMethods(),  
		AllowedHeaders:   connectcors.AllowedHeaders(),  
		ExposedHeaders:   connectcors.ExposedHeaders(), 
		AllowCredentials: false,                  
	})
	return c.Handler(h)
}


func main() {
	store := newTodoStore()                      
	svc := &todoServiceServer{store: store}    

	mux := http.NewServeMux()                    
	path, handler := todov1connect.NewTodoServiceHandler(svc) 
	mux.Handle(path, handler)                    

	addr := ":8080"                              
	log.Printf("Todo ConnectRPC server listening at %s", addr) 
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil { 
		log.Fatal(err)                        
	}
}