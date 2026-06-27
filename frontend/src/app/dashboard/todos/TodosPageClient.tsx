'use client';

import { useState, useEffect, useCallback } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

interface Todo {
  id: number;
  title: string;
  is_completed: boolean;
  created_at: string;
}

// Simulated JWT tokens for two tenants
const TENANT_TOKENS = {
  A: btoa(JSON.stringify({ tenant_id: 'tenant-A', user_id: 'user-1', exp: Date.now() / 1000 + 86400 })),
  B: btoa(JSON.stringify({ tenant_id: 'tenant-B', user_id: 'user-2', exp: Date.now() / 1000 + 86400 })),
};

export default function TodosPageClient({ tenantParam }: { tenantParam: string }) {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [title, setTitle] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [currentTenant, setCurrentTenant] = useState(tenantParam);

  const token = currentTenant === 'A' ? TENANT_TOKENS.A : TENANT_TOKENS.B;
  const apiUrl = `http://localhost:8081/api/v1/todos`;

  const fetchTodos = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const res = await fetch(apiUrl, {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      setTodos(data);
    } catch (e: any) {
      setError(e.message || 'Failed to fetch todos');
    } finally {
      setLoading(false);
    }
  }, [apiUrl, token]);

  useEffect(() => {
    fetchTodos();
  }, [fetchTodos]);

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) return;
    try {
      const res = await fetch(apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ title: title.trim() }),
      });
      if (!res.ok) throw new Error('Failed to create todo');
      const newTodo = await res.json();
      setTodos((prev) => [newTodo, ...prev]);
      setTitle('');
    } catch (e: any) {
      setError(e.message);
    }
  };

  const handleToggle = async (todo: Todo) => {
    try {
      const res = await fetch(`${apiUrl}/${todo.id}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
      });
      if (!res.ok) throw new Error('Failed to update todo');
      const updated = await res.json();
      setTodos((prev) => prev.map((t) => (t.id === updated.id ? updated : t)));
    } catch (e: any) {
      setError(e.message);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 p-8">
      <div className="mx-auto max-w-6xl">
        {/* Header */}
        <div className="mb-8 flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Todo Dashboard</h1>
            <p className="mt-1 text-sm text-gray-500">
              Current Tenant: <span className="font-semibold text-blue-600">tenant-{currentTenant.toLowerCase()}</span>
            </p>
          </div>
          <div className="flex gap-2">
            <Button
              variant={currentTenant === 'A' ? 'default' : 'outline'}
              onClick={() => { setCurrentTenant('A'); }}
            >
              Tenant A
            </Button>
            <Button
              variant={currentTenant === 'B' ? 'default' : 'outline'}
              onClick={() => { setCurrentTenant('B'); }}
            >
              Tenant B
            </Button>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
          {/* Left: Add Todo Form */}
          <div className="rounded-lg border bg-white p-6 shadow-sm">
            <h2 className="mb-4 text-xl font-semibold text-gray-800">Add New Todo</h2>
            <form onSubmit={handleAdd} className="flex gap-3">
              <Input
                type="text"
                placeholder="Enter todo title..."
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="flex-1"
              />
              <Button type="submit" disabled={!title.trim()}>
                Add
              </Button>
            </form>
          </div>

          {/* Right: Todo List */}
          <div className="rounded-lg border bg-white p-6 shadow-sm">
            <h2 className="mb-4 text-xl font-semibold text-gray-800">
              Todo List ({todos.length})
            </h2>

            {loading && <p className="text-gray-500">Loading...</p>}
            {error && (
              <div className="mb-4 rounded border border-red-200 bg-red-50 p-3 text-sm text-red-600">
                {error}
              </div>
            )}

            {!loading && todos.length === 0 && (
              <p className="text-gray-500">No todos yet. Add one above!</p>
            )}

            <ul className="space-y-2">
              {todos.map((todo) => (
                <li
                  key={todo.id}
                  className={`flex items-center justify-between rounded-md border p-3 transition-colors ${
                    todo.is_completed ? 'bg-green-50 border-green-200' : 'bg-white border-gray-200'
                  }`}
                >
                  <div className="flex items-center gap-3">
                    <span
                      className={`h-5 w-5 rounded-full border-2 flex items-center justify-center cursor-pointer ${
                        todo.is_completed ? 'bg-green-500 border-green-500' : 'border-gray-300'
                      }`}
                      onClick={() => handleToggle(todo)}
                    >
                      {todo.is_completed && (
                        <svg className="h-3 w-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                        </svg>
                      )}
                    </span>
                    <span
                      className={`text-sm ${todo.is_completed ? 'line-through text-gray-400' : 'text-gray-800'}`}
                    >
                      {todo.title}
                    </span>
                  </div>
                  <span className="text-xs text-gray-400">
                    {new Date(todo.created_at).toLocaleDateString()}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </div>
    </div>
  );
}
