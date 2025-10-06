<template>
    <div class="conversation-history">
        <div class="history-header">
            <h3>对话历史</h3>
            <button @click="createNewConversation" class="new-conversation-btn">
                + 新对话
            </button>
        </div>

        <div class="conversations-list">
            <div v-if="loading" class="loading">加载中...</div>
            <div v-if="error" class="error">{{ error }}</div>
            
            <div 
                v-for="conversation in conversations" 
                :key="conversation.id"
                :class="['conversation-item', { active: selectedConversation?.id === conversation.id }]"
                @click="selectConversation(conversation)"
            >
                <div class="conversation-title">
                    <input 
                        v-if="editingConversation?.id === conversation.id"
                        v-model="editingTitle"
                        @blur="saveEdit(conversation.id)"
                        @keyup.enter="saveEdit(conversation.id)"
                        @keyup.escape="cancelEdit"
                        class="edit-input"
                        ref="editInput"
                    />
                    <span v-else>{{ conversation.title }}</span>
                </div>
                <div class="conversation-meta">
                    <span class="conversation-date">{{ formatDate(conversation.updated_at) }}</span>
                    <div class="action-buttons">
                        <button 
                            v-if="editingConversation?.id !== conversation.id"
                            @click.stop="startEdit(conversation)"
                            class="edit-btn"
                            title="编辑标题"
                        >
                            ✏️
                        </button>
                        <button 
                            @click.stop="deleteConversation(conversation.id)"
                            class="delete-btn"
                            title="删除对话"
                        >
                            🗑️
                        </button>
                    </div>
                </div>
            </div>
            
            <div v-if="conversations.length === 0 && !loading" class="empty-state">
                暂无对话记录
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from 'vue'
import { 
    getConversations, 
    deleteConversation as apiDeleteConversation,
    createConversation,
    updateConversationTitle,
    type Conversation 
} from '../services/api'

const props = defineProps<{
    selectedConversation: Conversation | null
}>()

const emit = defineEmits<{
    conversationSelected: [conversation: Conversation | null]
    conversationDeleted: [conversationId: number]
    conversationUpdated: [conversation: Conversation]
}>()

const conversations = ref<Conversation[]>([])
const loading = ref(false)
const error = ref('')
const editingConversation = ref<Conversation | null>(null)
const editingTitle = ref('')
const editInput = ref<HTMLInputElement>()

async function loadConversations() {
    loading.value = true
    error.value = ''
    
    try {
        conversations.value = await getConversations()
    } catch (err: any) {
        error.value = err.message || '加载对话失败'
        console.error('Failed to load conversations:', err)
    } finally {
        loading.value = false
    }
}

function selectConversation(conversation: Conversation) {
    // 如果正在编辑，先取消编辑
    if (editingConversation.value) {
        cancelEdit()
    }
    emit('conversationSelected', conversation)
}

async function createNewConversation() {
    const title = prompt('Enter a new conversation title:')
    if (!title?.trim()) return
    
    try {
        const newConversation = await createConversation(title.trim())
        conversations.value.unshift(newConversation)
        emit('conversationSelected', newConversation)
    } catch (err: any) {
        alert('Create new conversation failed: ' + (err.message || 'Unknown error'))
        console.error('Failed to create conversation:', err)
    }
}

async function deleteConversation(conversationId: number) {
    if (!confirm('Delete this conversation? This action cannot be undone.')) return
    
    try {
        await apiDeleteConversation(conversationId)
        conversations.value = conversations.value.filter(c => c.id !== conversationId)
        emit('conversationDeleted', conversationId)
        
        // 如果删除的是当前选中的对话，清空选择
        if (props.selectedConversation?.id === conversationId) {
            emit('conversationSelected', null)
        }
    } catch (err: any) {
        alert('Delete Failed: ' + (err.message || 'Unknown error'))
        console.error('Failed to delete conversation:', err)
    }
}

function startEdit(conversation: Conversation) {
    editingConversation.value = conversation
    editingTitle.value = conversation.title
    
    // 等待DOM更新后聚焦输入框
    nextTick(() => {
        if (editInput.value) {
            editInput.value.focus()
            editInput.value.select()
        }
    })
}

async function saveEdit(conversationId: number) {
    if (!editingConversation.value || !editingTitle.value.trim()) {
        cancelEdit()
        return
    }
    
    const newTitle = editingTitle.value.trim()
    if (newTitle === editingConversation.value.title) {
        cancelEdit()
        return
    }
    
    try {
        await updateConversationTitle(conversationId, newTitle)
        
        // 更新本地数据
        const conversation = conversations.value.find(c => c.id === conversationId)
        if (conversation) {
            conversation.title = newTitle
            conversation.updated_at = new Date().toISOString()
            
            // 如果这是当前选中的对话，也更新选中状态
            if (props.selectedConversation?.id === conversationId) {
                emit('conversationUpdated', conversation)
            }
        }
        
        editingConversation.value = null
        editingTitle.value = ''
    } catch (err: any) {
        alert('Update title failed: ' + (err.message || 'Unknown error'))
        console.error('Failed to update conversation title:', err)
        cancelEdit()
    }
}

function cancelEdit() {
    editingConversation.value = null
    editingTitle.value = ''
}

function formatDate(dateString: string): string {
    const date = new Date(dateString)
    const now = new Date()
    const diffMs = now.getTime() - date.getTime()
    const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))
    
    if (diffDays === 0) {
        return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    } else if (diffDays === 1) {
        return 'Yesterday'
    } else if (diffDays < 7) {
        return `${diffDays}days ago`
    } else {
        return date.toLocaleDateString('zh-CN')
    }
}

// 监听选中对话的变化，更新列表中的活跃状态
watch(() => props.selectedConversation, () => {
    // 这里可以添加额外的逻辑，比如滚动到选中的对话
}, { immediate: true })

onMounted(() => {
    loadConversations()
})
</script>

<style scoped>
.conversation-history {
    width: 320px;
    min-width: 280px;
    height: 100%;
    background: #f8f9fa;
    border-right: 1px solid #e0e0e0;
    display: flex;
    flex-direction: column;
    box-shadow: 2px 0 4px rgba(0,0,0,0.1);
    flex-shrink: 0;
}

.history-header {
    padding: 20px;
    border-bottom: 1px solid #e0e0e0;
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: linear-gradient(135deg, #f8f9fa 0%, #e9ecef 100%);
}

.history-header h3 {
    margin: 0;
    color: #333;
    font-size: 18px;
    font-weight: 600;
}

.new-conversation-btn {
    padding: 8px 16px;
    background: linear-gradient(135deg, #007bff 0%, #0056b3 100%);
    color: white;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    font-size: 13px;
    font-weight: 500;
    transition: all 0.2s ease;
    box-shadow: 0 2px 6px rgba(0,123,255,0.3);
}

.new-conversation-btn:hover {
    background: linear-gradient(135deg, #0056b3 0%, #004085 100%);
    transform: translateY(-1px);
    box-shadow: 0 4px 10px rgba(0,123,255,0.4);
}

.conversations-list {
    flex: 1;
    overflow-y: auto;
    padding: 8px 0;
}

.conversation-item {
    padding: 16px 20px;
    cursor: pointer;
    border-bottom: 1px solid #f0f0f0;
    transition: all 0.2s ease;
    position: relative;
}

.conversation-item:hover {
    background: #e9ecef;
    transform: translateX(2px);
}

.conversation-item.active {
    background: linear-gradient(135deg, #007bff 0%, #0056b3 100%);
    color: white;
    box-shadow: 0 2px 8px rgba(0,123,255,0.3);
}

.conversation-title {
    font-weight: 500;
    margin-bottom: 6px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 14px;
}

.conversation-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 12px;
    opacity: 0.7;
}

.conversation-date {
    flex: 1;
}

.action-buttons {
    display: flex;
    gap: 4px;
}

.edit-btn, .delete-btn {
    background: none;
    border: none;
    cursor: pointer;
    padding: 2px;
    opacity: 0.6;
    transition: opacity 0.2s;
    font-size: 12px;
}

.edit-btn:hover, .delete-btn:hover {
    opacity: 1;
}

.conversation-item.active .edit-btn,
.conversation-item.active .delete-btn {
    opacity: 0.8;
}

.edit-input {
    width: 100%;
    background: transparent;
    border: 1px solid #007bff;
    border-radius: 3px;
    padding: 2px 4px;
    font-size: 14px;
    color: inherit;
    outline: none;
}

.conversation-item.active .edit-input {
    border-color: white;
    color: white;
}

.conversation-item.active .edit-input::placeholder {
    color: rgba(255, 255, 255, 0.7);
}

.loading, .error, .empty-state {
    padding: 16px;
    text-align: center;
    color: #666;
    font-size: 14px;
}

.error {
    color: #dc3545;
}

.empty-state {
    color: #999;
}

/* 滚动条样式 */
.conversations-list::-webkit-scrollbar {
    width: 6px;
}

.conversations-list::-webkit-scrollbar-track {
    background: #f1f1f1;
    border-radius: 3px;
}

.conversations-list::-webkit-scrollbar-thumb {
    background: linear-gradient(135deg, #007bff 0%, #0056b3 100%);
    border-radius: 3px;
}

.conversations-list::-webkit-scrollbar-thumb:hover {
    background: linear-gradient(135deg, #0056b3 0%, #004085 100%);
}
</style>
