<template>
    <div class="app">
        <header>
            <h2>Go Project</h2>
            <nav class="tabs">
                <button 
                    :class="{ active: activeTab === 'todos' }" 
                    @click="activeTab = 'todos'"
                >
                    Todos
                </button>
                <button 
                    :class="{ active: activeTab === 'chat' }" 
                    @click="activeTab = 'chat'"
                >
                    AI Chat
                </button>
            </nav>
        </header>

        <!-- Todos Tab -->
        <div v-if="activeTab === 'todos'" class="tab-content">
            <section class="new">
                <h3>Todo Form</h3>
                <form @submit.prevent="onAdd">
                    <input v-model="title" placeholder="Add todo title" required />
                    <input v-model="description" placeholder="Add todo description" required />
                    <button type="submit">{{ editingId === null ? 'Post Todo' : 'Update Todo' }}</button>
                    <button type="button" @click="reload">Reload</button>
                    <button v-if="editingId !== null" type="button" @click="cancelEdit">Cancel</button>
                </form>
            </section>

            <section class="list">
                <h3>Todo List</h3>
                <label>
                    <select v-model="filter">
                        <option value="">Get All</option>
                        <option value="true">Filter Completed</option>
                        <option value="false">Filter Active</option>
                    </select>
                </label>
                <div v-if="store.loading">Loading...</div>
                <div v-if="store.error" class="error">{{ store.error }}</div>

                <ul>
                    <li v-for="t in store.todos" :key="t.id || 0" class="todo-item">
                        <div class="todo-main">
                            <input type="checkbox" :checked="t.completed" @change="toggle(t)" />
                            <span :class="{ done: t.completed }">{{ t.title }}</span>
                            <span :class="{ done: t.completed }">{{ t.description }}</span>
                            <button @click="edit(t.id)">Update</button>
                            <button @click="del(t.id)">Delete</button>
                        </div>
                        
                        <!-- File upload section -->
                        <div class="file-section">
                            <input 
                                type="file" 
                                :id="`file-${t.id}`"
                                @change="handleFileUpload(t.id, $event)"
                                accept=".txt,.md,.py,.png,.jpg,.jpeg"
                                style="display: none"
                            />
                            <label :for="`file-${t.id}`" class="file-upload-btn" :class="{ uploading: uploadingFiles.has(t.id || 0) }">
                                {{ uploadingFiles.has(t.id || 0) ? '⏳ Uploading...' : '📎 Upload File' }}
                            </label>
                            
                            <!-- File list -->
                            <div v-if="t.files && t.files.length > 0" class="file-list">
                                <div v-for="file in t.files" :key="file.id" class="file-item">
                                    <span class="file-name">{{ file.original_name }}</span>
                                    <span class="file-size">({{ formatFileSize(file.file_size) }})</span>
                                    <button @click="viewFile(file.id)" class="view-btn">View</button>
                                    <button @click="deleteFile(file.id)" class="delete-btn">Delete</button>
                                </div>
                            </div>
                        </div>
                    </li>
                </ul>
            </section>

            <footer class="pagination" v-if="store.meta">
                <button :disabled="!hasPrev" @click="goPrev">Prev</button>
                <span>Page {{ store.meta.page }} / {{ store.meta.total_pages }}</span>
                <button :disabled="!hasNext" @click="goNext">Next</button>
            </footer>
        </div>

        <!-- Chat Tab -->
        <div v-if="activeTab === 'chat'" class="tab-content">
            <MessageTest />
        </div>

        <!-- File Viewer Modal -->
        <div v-if="viewingFileContent" class="file-viewer-modal" @click="closeFileViewer">
            <div class="file-viewer-content" @click.stop>
                <div class="file-viewer-header">
                    <h3>{{ viewingFileName }}</h3>
                    <button @click="closeFileViewer" class="close-btn">×</button>
                </div>
                <div class="file-viewer-body">
                    <pre>{{ viewingFileContent }}</pre>
                </div>
            </div>
        </div>
    </div>
</template>


<script setup lang="ts">
import { ref, watch, computed, onMounted } from 'vue'
import { useTodoStore } from './stores/todo'
import MessageTest from './components/MessageTest.vue'
import { uploadTodoFile, getTodoFileContent, deleteTodoFile } from './services/api'

const store = useTodoStore()
const title = ref('')
const description = ref('')
const filter = ref('')
const editingId = ref<number | null>(null)
const activeTab = ref<'todos' | 'chat'>('todos')
const uploadingFiles = ref<Set<number>>(new Set())
const viewingFileContent = ref<string | null>(null)
const viewingFileName = ref<string | null>(null)

function reload() {
    store.fetchTodos()
}


async function onAdd() {
    
    if (editingId.value === null) {
        await store.addTodo(title.value.trim(), description.value.trim() || undefined)
        store.setPage(1)
        await store.fetchTodos()
    } else {
        try {
          const payload: any = { title: title.value.trim(), description: description.value.trim() || null }
          await store.patchTodo(editingId.value, payload)
          await store.fetchTodos()
        } catch (e) {
        } finally {
          editingId.value = null
        }
    }
    title.value = ''
    description.value = ''
}


async function toggle(t: any) {
    await store.patchTodo(t.id, { completed: !t.completed })
}

async function del(id: number | null) {
    if (id === null) return
    try {
        if (!confirm('Delete this todo?')) return
        await store.removeTodo(id)
    } catch (e) {
        console.error('failed to delete todo', e)
    }
}

async function edit(id: number | null) {
    if (id === null) return
    try {
        const todo = await store.getTodo(id)
        title.value = todo?.title || ''
        description.value = todo?.description || ''
        editingId.value = todo?.id ?? null
    } catch (e) {
        console.error('failed to load todo for edit', e)
    }
} 

function cancelEdit() {
    editingId.value = null
    title.value = ''
    description.value = ''
}

watch(filter, (v) => {
    if (v === '') store.setFilterCompleted(undefined)
    else store.setFilterCompleted(v)
    store.setPage(1)
    store.fetchTodos()
})


const hasPrev = computed(() => !!(store.meta && store.meta.page > 1))
const hasNext = computed(() => !!(store.meta && store.meta.page < (store.meta.total_pages || 0)))


function goPrev() {
    if (!store.meta) return
    store.setPage(store.meta.page - 1)
    store.fetchTodos()
}

function goNext() {
    if (!store.meta) return
    store.setPage(store.meta.page + 1)
    store.fetchTodos()
}

// File handling functions
async function handleFileUpload(todoId: number | null, event: Event) {
    if (!todoId) return
    
    const target = event.target as HTMLInputElement
    const file = target.files?.[0]
    if (!file) return

    // Validate file type
    const allowedTypes = ['.txt', '.md', '.py', '.png', '.jpg', '.jpeg']
    const fileExtension = '.' + file.name.split('.').pop()?.toLowerCase()
    if (!allowedTypes.includes(fileExtension)) {
        alert('Only .txt, .md, .py, .png, .jpg files are allowed')
        return
    }

    // Validate file size (10MB max)
    if (file.size > 10 * 1024 * 1024) {
        alert('File size too large. Maximum size is 10MB')
        return
    }

    uploadingFiles.value.add(todoId)
    
    try {
        await uploadTodoFile(todoId, file)
        // Reload todos to get updated file list
        await store.fetchTodos()
        alert('File uploaded successfully!')
    } catch (error) {
        console.error('File upload failed:', error)
        alert('File upload failed. Please try again.')
    } finally {
        uploadingFiles.value.delete(todoId)
        // Reset file input
        target.value = ''
    }
}

async function viewFile(fileId: number) {
    try {
        const response = await getTodoFileContent(fileId)
        viewingFileContent.value = response.content
        // Find file name
        const todo = store.todos.find(t => t.files?.some(f => f.id === fileId))
        const file = todo?.files?.find(f => f.id === fileId)
        viewingFileName.value = file?.original_name || 'Unknown file'
    } catch (error) {
        console.error('Failed to load file content:', error)
        alert('Failed to load file content')
    }
}

async function deleteFile(fileId: number) {
    if (!confirm('Are you sure you want to delete this file?')) return
    
    try {
        await deleteTodoFile(fileId)
        // Reload todos to get updated file list
        await store.fetchTodos()
        alert('File deleted successfully!')
    } catch (error) {
        console.error('Failed to delete file:', error)
        alert('Failed to delete file')
    }
}

function formatFileSize(bytes: number): string {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

function closeFileViewer() {
    viewingFileContent.value = null
    viewingFileName.value = null
}

onMounted(() => {
    store.fetchTodos()
})
</script>


<style scoped>
    .app { max-width: 1600px; margin: 64px auto; font-family: system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial }
    
    header {
        margin-bottom: 24px;
        padding-bottom: 16px;
        border-bottom: 2px solid #e0e0e0;
    }
    
    header h2 { 
        margin: 0 0 16px 0; 
        color: #333;
    }
    
    .tabs {
        display: flex;
        gap: 8px;
    }
    
    .tabs button {
        padding: 8px 16px;
        border: 1px solid #ddd;
        background: white;
        cursor: pointer;
        border-radius: 4px 4px 0 0;
        transition: all 0.2s;
    }
    
    .tabs button:hover {
        background: #f8f9fa;
    }
    
    .tabs button.active {
        background: #007bff;
        color: white;
        border-color: #007bff;
    }
    
    .tab-content {
        min-height: 400px;
    }
    
    .new form { display:flex; gap:8px }
    .new input { flex:1; padding:8px }
    button { padding:6px 10px }
    .list ul { list-style:none; padding:0 }
    .todo-item { 
        display: flex; 
        flex-direction: column; 
        gap: 8px; 
        padding: 12px 0; 
        border-bottom: 1px solid #eee;
        position: relative;
    }
    
    .todo-item .done { text-decoration: line-through; opacity:0.7 }
    
    .todo-main {
        display: flex;
        align-items: center;
        gap: 8px;
    }
    
    .file-section {
        margin-top: 8px;
        padding: 8px;
        background: #f8f9fa;
        border-radius: 4px;
        border: 1px solid #e9ecef;
    }
    
    .file-upload-btn {
        display: inline-block;
        padding: 4px 8px;
        background: #007bff;
        color: white;
        border-radius: 4px;
        cursor: pointer;
        font-size: 12px;
        margin-bottom: 8px;
    }
    
    .file-upload-btn:hover {
        background: #0056b3;
    }
    
    .file-upload-btn.uploading {
        background: #6c757d;
        cursor: not-allowed;
    }
    
    .file-list {
        margin-top: 8px;
    }
    
    .file-item {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 4px 0;
        font-size: 12px;
    }
    
    .file-name {
        font-weight: 500;
        color: #333;
    }
    
    .file-size {
        color: #666;
    }
    
    .view-btn, .delete-btn {
        padding: 2px 6px;
        font-size: 10px;
        border: none;
        border-radius: 3px;
        cursor: pointer;
    }
    
    .view-btn {
        background: #28a745;
        color: white;
    }
    
    .view-btn:hover {
        background: #1e7e34;
    }
    
    .delete-btn {
        background: #dc3545;
        color: white;
    }
    
    .delete-btn:hover {
        background: #c82333;
    }
    
    .file-viewer-modal {
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: rgba(0, 0, 0, 0.5);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    }
    
    .file-viewer-content {
        background: white;
        border-radius: 8px;
        width: 80%;
        max-width: 800px;
        max-height: 80%;
        display: flex;
        flex-direction: column;
    }
    
    .file-viewer-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid #eee;
    }
    
    .file-viewer-header h3 {
        margin: 0;
        color: #333;
    }
    
    .close-btn {
        background: none;
        border: none;
        font-size: 24px;
        cursor: pointer;
        color: #666;
    }
    
    .close-btn:hover {
        color: #333;
    }
    
    .file-viewer-body {
        flex: 1;
        overflow: auto;
        padding: 16px;
    }
    
    .file-viewer-body pre {
        margin: 0;
        white-space: pre-wrap;
        word-wrap: break-word;
        font-family: 'Courier New', monospace;
        font-size: 14px;
        line-height: 1.4;
    }
    
    .error { color: #b00020 }
    .pagination { display:flex; gap:12px; align-items:center; justify-content:center; margin-top:16px }
</style>