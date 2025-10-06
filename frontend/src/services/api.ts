import axios from 'axios'


const api = axios.create({
        baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8081',
        timeout: 60000, // 增加到30秒，AI API调用需要更长时间
})


export interface Todo {
        id: number | null 
        title: string
        description?: string | null
        completed: boolean
        user_id?: number
        created_at?: string
        updated_at?: string
        files?: TodoFile[]
}

export interface TodoFile {
        id: number
        todo_id: number
        user_id: number
        file_name: string
        original_name: string
        file_type: string
        file_size: number
        file_path: string
        mime_type: string
        created_at: string
        updated_at: string
}


export interface Meta {
        page: number
        page_size: number
        total: number
        total_pages: number
}


export async function listTodos(params: { page?: number; page_size?: number; completed?: boolean | string; sort?: string } = {}) {
        const res = await api.get('/api/todos', { params })
        return res.data.data as { items: Todo[]; meta: Meta }
}


export async function getTodo(id: number) {
        const res = await api.get(`/api/todos/${id}`)
        return res.data.data as Todo
}


export async function createTodo(payload: { title: string; description?: string; completed?: boolean }) {
        const res = await api.post('/api/todos', payload)
        return res.data.data as Todo
}


export async function updateTodo(id: number, payload: Partial<{ title: string; description: string | null; completed: boolean }>) {
        const res = await api.patch(`/api/todos/${id}`, payload)
        return res.data.data as Todo
}


export async function deleteTodo(id: number) {
        const res = await api.delete(`/api/todos/${id}`)
        return res.data.data
}

// Message API
export interface Message {
        role: string
        content: string
}

export interface MessageResponse {
        id: string
        model: string
        content: string
        role: string
        usage: {
                input_tokens: number
                output_tokens: number
                total_tokens: number
        }
}

export async function sendMessage(message: Message, apiVersion: string = 'v2', enableThinking: boolean = false, conversationId?: number): Promise<MessageResponse> {
        const params: any = { 
                api_version: apiVersion,
                enable_thinking: enableThinking
        }
        
        if (conversationId) {
                params.conversation_id = conversationId
        }
        
        const res = await api.post('/api/send-message', message, { params })
        return res.data
}

// Conversation API
export interface Conversation {
        id: number
        title: string
        user_id: number
        created_at: string
        updated_at: string
}

export interface ConversationMessage {
        id: number
        conversation_id: number
        role: string
        content: string
        model: string
        enable_thinking: boolean
        token_usage: string
        created_at: string
}

export interface ConversationWithMessages extends Conversation {
        messages: ConversationMessage[]
}

export async function getConversations(): Promise<Conversation[]> {
        const res = await api.get('/api/conversations')
        return res.data.data
}

export async function getConversation(id: number): Promise<ConversationWithMessages> {
        const res = await api.get(`/api/conversations/${id}`)
        return res.data.data
}

export async function createConversation(title: string): Promise<Conversation> {
        const res = await api.post('/api/conversations', { title })
        return res.data.data
}

export async function deleteConversation(id: number): Promise<void> {
        await api.delete(`/api/conversations/${id}`)
}

export async function updateConversationTitle(id: number, title: string): Promise<void> {
        await api.put(`/api/conversations/${id}/title`, { title })
}

// Todo File Upload API
export async function uploadTodoFile(todoId: number, file: File): Promise<TodoFile> {
        const formData = new FormData()
        formData.append('file', file)
        
        const res = await api.post(`/api/todos/${todoId}/files`, formData, {
                headers: {
                        'Content-Type': 'multipart/form-data',
                },
        })
        return res.data.data
}

export async function getTodoFiles(todoId: number): Promise<TodoFile[]> {
        const res = await api.get(`/api/todos/${todoId}/files`)
        return res.data.data
}

export async function getTodoFileContent(fileId: number): Promise<{ content: string }> {
        const res = await api.get(`/api/todos/files/${fileId}/content`)
        return res.data.data
}

export async function deleteTodoFile(fileId: number): Promise<void> {
        await api.delete(`/api/todos/files/${fileId}`)
}