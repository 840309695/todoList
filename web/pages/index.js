import { useEffect, useMemo, useState } from "react";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { create } from "@bufbuild/protobuf";


import { TodoService, GetTasksRequestSchema, AddTaskRequestSchema, DeleteTaskRequestSchema } from "../src/gen/proto/todo/v1/todo_pb.js";

export default function Home() {
  const [tasks, setTasks] = useState([]);
  const [text, setText] = useState("");
  const [loading, setLoading] = useState(false);

  const client = useMemo(() => {
    const transport = createConnectTransport({
      baseUrl: "http://localhost:8080"
    });
    return createClient(TodoService, transport);
  }, []);

  const loadTasks = async () => {
    setLoading(true);
    try {
      const req = create(GetTasksRequestSchema, {});
      const res = await client.getTasks(req);
      setTasks(res.tasks);
    } catch (err) {
      console.error("GetTasks error:", err);
      alert("获取任务失败，请检查后端是否已启动");
    } finally {
      setLoading(false);
    }
  };

  const addTask = async () => {
    const t = text.trim();
    if (!t) return;
    try {
      const req = create(AddTaskRequestSchema, { text: t });
      await client.addTask(req);
      setText("");
      await loadTasks();
    } catch (err) {
      console.error("AddTask error:", err);
      alert("添加任务失败，请检查后端是否已启动");
    }
  };

  const deleteTask = async (id) => {
    if (!confirm("确定要删除这个任务吗？")) return;
    
    try {
      const req = create(DeleteTaskRequestSchema, { id });
      await client.deleteTask(req);
      await loadTasks();
    } catch (err) {
      console.error("DeleteTask error:", err);
      alert("删除任务失败");
    }
  };

  useEffect(() => {
    loadTasks();
  }, []);

  return (
    <div className="max-w-2xl mx-auto p-6">
      {/* 标题 */}
      <h1 className="text-3xl font-bold text-center mb-8 text-gray-800">
        Todo List
      </h1>

      {/* 添加任务 */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <div className="flex gap-3">
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="输入任务..."
            className="flex-1 px-4 py-2 border rounded-lg focus:outline-none focus:border-blue-500"
            onKeyPress={(e) => e.key === 'Enter' && addTask()}
          />
          <button 
            onClick={addTask} 
            disabled={!text.trim()}
            className={`px-6 py-2 rounded-lg font-medium ${
              text.trim() 
                ? 'bg-blue-500 hover:bg-blue-600 text-white' 
                : 'bg-gray-200 text-gray-400'
            }`}
          >
            添加
          </button>
          <button 
            onClick={loadTasks} 
            disabled={loading} 
            className={`px-4 py-2 rounded-lg ${
              loading 
                ? 'bg-gray-200 text-gray-400' 
                : 'bg-green-500 hover:bg-green-600 text-white'
            }`}
          >
            {loading ? "加载中..." : "刷新"}
          </button>
        </div>
      </div>

      {/* 任务列表 */}
      <div className="bg-white rounded-lg shadow">
        {tasks.length === 0 ? (
          <div className="text-center py-12 text-gray-500">
            <div className="text-4xl mb-4"></div>
            <p>暂无任务</p>
          </div>
        ) : (
          <div>
            
            <div>
              {tasks.map((task) => (
                <div 
                  key={task.id} 
                  className="flex items-center gap-3 p-4 border-b last:border-b-0 hover:bg-gray-50"
                >
                
                  <span className="flex-1 text-gray-800">
                    {task.text}
                  </span>
                  <button
                    onClick={() => deleteTask(task.id)}
                    className="px-3 py-1 bg-red-500 hover:bg-red-600 text-white text-sm rounded transition-colors"
                  >
                    删除
                  </button>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}