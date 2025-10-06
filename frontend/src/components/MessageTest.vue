<template>
    <div class="message-app">
        <div class="chat-layout">
            <!-- 对话历史侧边栏 -->
            <ConversationHistory 
                :selectedConversation="selectedConversation"
                @conversation-selected="handleConversationSelected"
                @conversation-deleted="handleConversationDeleted"
                @conversation-updated="handleConversationUpdated"
            />
            
            <!-- 主聊天区域 -->
            <div class="chat-main">
                <header class="chat-header">
                    <h2>{{ selectedConversation ? selectedConversation.title : 'AI Chat' }}</h2>
                    <div v-if="selectedConversation" class="conversation-info">
                        <span class="conversation-id">ID: {{ selectedConversation.id }}</span>
                        <span class="last-updated">{{ formatDate(selectedConversation.updated_at) }}</span>
                    </div>
                </header>

                <div class="chat-container">
                    <div class="messages" ref="messagesContainer">
                        <div 
                            v-for="message in messages" 
                            :key="message.id" 
                            :class="['message', message.role]"
                        >
                            <div class="message-header">
                                <span class="role">{{ message.role }}</span>
                                <span v-if="message.usage" class="tokens">
                                    Tokens: {{ message.usage.total_tokens }}
                                </span>
                            </div>
                            <div class="message-content">{{ message.content }}</div>
                        </div>
                        <div v-if="loading" class="message assistant loading">
                            <div class="message-content">
                                <div class="loading-dots">
                                    <span></span>
                                    <span></span>
                                    <span></span>
                                </div>
                                AI正在思考中...
                            </div>
                        </div>
                    </div>

                    <form @submit.prevent="sendMessage" class="message-form">
                        <div class="form-row">
                            <input 
                                v-model="newMessage" 
                                placeholder="输入你的消息..." 
                                required 
                                :disabled="loading"
                            />
                            <select v-model="apiVersion" :disabled="loading">
                                <option value="v2">API v2 (DeepSeek-V3.1)</option>
                                <option value="v1">API v1 (DeepSeek-V3.1)</option>
                            </select>
                            <label class="thinking-toggle">
                                <input 
                                    type="checkbox" 
                                    v-model="enableThinking" 
                                    :disabled="loading"
                                />
                                <span>深度思考</span>
                            </label>
                            <button type="submit" :disabled="loading || !newMessage.trim()">
                                {{ loading ? '发送中...' : '发送' }}
                            </button>
                        </div>
                    </form>
                </div>

                <section class="info" v-if="lastResponse">
                    <h3>最后响应信息</h3>
                    <div class="info-item">
                        <strong>模型:</strong> {{ lastResponse.model }}
                    </div>
                    <div class="info-item">
                        <strong>响应ID:</strong> {{ lastResponse.id }}
                    </div>
                    <div class="info-item">
                        <strong>深度思考:</strong> {{ enableThinking ? '已启用' : '未启用' }}
                    </div>
                    <div class="info-item">
                        <strong>Token使用:</strong> 
                        输入 {{ lastResponse.usage.input_tokens }}, 
                        输出 {{ lastResponse.usage.output_tokens }}, 
                        总计 {{ lastResponse.usage.total_tokens }}
                    </div>
                </section>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import { sendMessage as apiSendMessage, getConversation } from '../services/api'
import type { Message, MessageResponse, Conversation } from '../services/api'
import ConversationHistory from './ConversationHistory.vue'

const messages = ref<MessageResponse[]>([])
const newMessage = ref('')
const apiVersion = ref('v2')
const enableThinking = ref(false)
const loading = ref(false)
const lastResponse = ref<MessageResponse | null>(null)
const messagesContainer = ref<HTMLElement>()
const selectedConversation = ref<Conversation | null>(null)

async function sendMessage() {
    if (!newMessage.value.trim() || loading.value) return

    const userMessage: Message = {
        role: 'user',
        content: newMessage.value.trim()
    }

    // 添加用户消息到显示列表
    const userMessageDisplay: MessageResponse = {
        id: `user-${Date.now()}`,
        model: 'user',
        content: userMessage.content,
        role: 'user',
        usage: {
            input_tokens: 0,
            output_tokens: 0,
            total_tokens: 0
        }
    }
    messages.value.push(userMessageDisplay)

    newMessage.value = ''
    loading.value = true

    try {
        console.log('发送消息到API...', { 
            message: userMessage, 
            apiVersion: apiVersion.value, 
            enableThinking: enableThinking.value,
            conversationId: selectedConversation.value?.id
        })
        
        const response = await apiSendMessage(
            userMessage, 
            apiVersion.value, 
            enableThinking.value,
            selectedConversation.value?.id
        )
        console.log('API响应:', response)
        
        messages.value.push(response)
        lastResponse.value = response
        
        // 滚动到底部
        await nextTick()
        if (messagesContainer.value) {
            messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
        }
    } catch (error: any) {
        console.error('发送消息失败:', error)
        
        let errorMessage = '发送失败'
        if (error.code === 'ECONNABORTED') {
            errorMessage = '请求超时，请稍后重试'
        } else if (error.response) {
            errorMessage = `服务器错误: ${error.response.status} - ${error.response.data?.error || error.response.statusText}`
        } else if (error.request) {
            errorMessage = '网络连接失败，请检查后端服务是否运行'
        } else {
            errorMessage = `发送失败: ${error.message}`
        }
        
        const errorResponse: MessageResponse = {
            id: `error-${Date.now()}`,
            model: 'error',
            content: errorMessage,
            role: 'assistant',
            usage: {
                input_tokens: 0,
                output_tokens: 0,
                total_tokens: 0
            }
        }
        messages.value.push(errorResponse)
    } finally {
        loading.value = false
    }
}

async function handleConversationSelected(conversation: Conversation | null) {
    selectedConversation.value = conversation
    
    if (conversation) {
        // 加载对话历史
        try {
            const conversationWithMessages = await getConversation(conversation.id)
            messages.value = conversationWithMessages.messages.map(msg => ({
                id: `msg-${msg.id}`,
                model: msg.model,
                content: msg.content,
                role: msg.role,
                usage: JSON.parse(msg.token_usage || '{"input_tokens":0,"output_tokens":0,"total_tokens":0}')
            }))
            
            // 滚动到底部
            await nextTick()
            if (messagesContainer.value) {
                messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
            }
        } catch (error) {
            console.error('加载对话失败:', error)
            messages.value = []
        }
    } else {
        // 清空消息
        messages.value = []
    }
}

function handleConversationDeleted(conversationId: number) {
    if (selectedConversation.value?.id === conversationId) {
        selectedConversation.value = null
        messages.value = []
    }
}

function handleConversationUpdated(conversation: Conversation) {
    // 更新当前选中的对话信息
    if (selectedConversation.value?.id === conversation.id) {
        selectedConversation.value = conversation
    }
}

function formatDate(dateString: string): string {
    const date = new Date(dateString)
    return date.toLocaleString('zh-CN')
}

onMounted(() => {
    // 添加欢迎消息
    const welcomeMessage: MessageResponse = {
        id: 'welcome',
        model: 'system',
        content: '欢迎使用AI聊天！请选择一个对话或创建新对话开始聊天。',
        role: 'assistant',
        usage: {
            input_tokens: 0,
            output_tokens: 0,
            total_tokens: 0
        }
    }
    messages.value.push(welcomeMessage)
})
</script>

<style scoped>
.message-app {
    height: 100vh;
    display: flex;
    flex-direction: column;
    max-width: 100%;
    margin: 0;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    padding: 0;
    overflow: hidden;
}

.chat-layout {
    display: flex;
    height: 100%;
    background: white;
    border-radius: 0;
    overflow: hidden;
    box-shadow: none;
    margin: 0;
    max-width: 100%;
}

.chat-main {
    flex: 1;
    display: flex;
    flex-direction: column;
    background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
    min-width: 0;
    width: calc(100% - 300px);
    max-width: calc(100vw - 300px);
}

.chat-header {
    padding: 24px 40px;
    border-bottom: 2px solid rgba(255,255,255,0.2);
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    backdrop-filter: blur(10px);
}

.chat-header h2 {
    margin: 0 0 12px 0;
    color: white;
    font-size: 24px;
    font-weight: 700;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
}

.conversation-info {
    display: flex;
    gap: 20px;
    font-size: 14px;
    color: rgba(255,255,255,0.9);
}

.conversation-id {
    font-family: 'JetBrains Mono', monospace;
    background: rgba(255,255,255,0.2);
    padding: 6px 12px;
    border-radius: 8px;
    backdrop-filter: blur(5px);
    border: 1px solid rgba(255,255,255,0.3);
}

.chat-container {
    flex: 1;
    display: flex;
    flex-direction: column;
    height: calc(100vh - 180px);
    max-width: 100%;
}

.messages {
    flex: 1;
    overflow-y: auto;
    padding: 40px 60px;
    background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
    background-image: 
        radial-gradient(circle at 30px 30px, rgba(102,126,234,0.08) 2px, transparent 2px),
        radial-gradient(circle at 60px 60px, rgba(118,75,162,0.05) 2px, transparent 2px);
    background-size: 60px 60px;
    max-width: 100%;
}

.message {
    margin-bottom: 32px;
    padding: 24px 32px;
    border-radius: 20px;
    max-width: 95%;
    box-shadow: 0 8px 32px rgba(0,0,0,0.12);
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    backdrop-filter: blur(10px);
    border: 1px solid rgba(255,255,255,0.2);
}

.message:hover {
    transform: translateY(-2px) scale(1.01);
    box-shadow: 0 12px 40px rgba(0,0,0,0.18);
}

.message.user {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    margin-left: auto;
    border-bottom-right-radius: 8px;
    border: 1px solid rgba(255,255,255,0.3);
    text-shadow: 0 1px 2px rgba(0,0,0,0.3);
}

.message.assistant {
    background: rgba(255,255,255,0.95);
    border: 1px solid rgba(255,255,255,0.3);
    margin-right: auto;
    border-bottom-left-radius: 8px;
    box-shadow: 0 8px 32px rgba(102,126,234,0.15);
    backdrop-filter: blur(10px);
}

.message.system {
    background: linear-gradient(135deg, rgba(255,255,255,0.9) 0%, rgba(240,240,240,0.9) 100%);
    color: #666;
    margin: 0 auto;
    text-align: center;
    max-width: 100%;
    border-radius: 25px;
    border: 2px solid rgba(102,126,234,0.3);
}

.message.error {
    background: linear-gradient(135deg, rgba(255,107,107,0.9) 0%, rgba(255,82,82,0.9) 100%);
    color: white;
    border: 1px solid rgba(255,255,255,0.3);
    margin: 0 auto;
    max-width: 100%;
    text-shadow: 0 1px 2px rgba(0,0,0,0.3);
}

.message-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    font-size: 0.9em;
    opacity: 0.9;
    font-weight: 600;
}

.role {
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.5px;
}

.tokens {
    font-size: 0.85em;
    opacity: 0.8;
}

.message-content {
    line-height: 1.7;
    white-space: pre-wrap;
    font-size: 16px;
    font-weight: 400;
}

.message-form {
    padding: 32px 60px;
    background: rgba(255,255,255,0.95);
    border-top: 2px solid rgba(102,126,234,0.2);
    box-shadow: 0 -8px 32px rgba(0,0,0,0.1);
    backdrop-filter: blur(10px);
}

.form-row {
    display: flex;
    gap: 20px;
    align-items: center;
    flex-wrap: wrap;
    max-width: 100%;
}

.form-row input {
    flex: 1;
    min-width: 400px;
    padding: 18px 24px;
    border: 2px solid rgba(102,126,234,0.3);
    border-radius: 15px;
    font-size: 16px;
    transition: all 0.3s ease;
    background: rgba(255,255,255,0.9);
    backdrop-filter: blur(5px);
    box-shadow: 0 4px 16px rgba(0,0,0,0.1);
}

.form-row input:focus {
    outline: none;
    border-color: #667eea;
    box-shadow: 0 0 0 4px rgba(102,126,234,0.2), 0 8px 24px rgba(0,0,0,0.15);
    transform: translateY(-1px);
}

.form-row select {
    padding: 14px 18px;
    border: 2px solid #e0e0e0;
    border-radius: 8px;
    background: white;
    font-size: 15px;
    min-width: 200px;
    transition: all 0.2s ease;
}

.form-row select:focus {
    outline: none;
    border-color: #007bff;
    box-shadow: 0 0 0 3px rgba(0,123,255,0.1);
}

.thinking-toggle {
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 16px;
    border: 1px solid #ced4da;
    border-radius: 0.25rem;
    background-color: #fff;
    cursor: pointer;
    font-size: 1rem;
    transition: background-color 0.15s ease-in-out, border-color 0.15s ease-in-out;
    min-width: 120px; /* Set a minimum width for better control */
    user-select: none; /* Prevent text selection */
}

.thinking-toggle:hover {
    background-color: #f8f9fa;
    border-color: #007bff;
}

.thinking-toggle input[type="checkbox"] {
    margin-right: 0.5rem; /* Add some space between checkbox and label text */
}

.thinking-toggle span {
    font-weight: 500;
    color: #495057; /* Match span color with your design */
}
.form-row button {
    padding: 14px 28px;
    background: linear-gradient(135deg, #007bff 0%, #0056b3 100%);
    color: white;
    border: none;
    border-radius: 15px;
    cursor: pointer;
    font-size: 15px;
    font-weight: 600;
    transition: all 0.2s ease;
    box-shadow: 0 2px 8px rgba(0,123,255,0.3);
    min-width: 120px;
}

.form-row button:hover:not(:disabled) {
    background: linear-gradient(135deg, #0056b3 0%, #004085 100%);
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(0,123,255,0.4);
}

.form-row button:disabled {
    background: linear-gradient(135deg, #a0a0a0 0%, #808080 100%);
    cursor: not-allowed;
    transform: none;
    box-shadow: none;
}

.info {
    padding: 32px 60px;
    background: linear-gradient(135deg, rgba(255,255,255,0.9) 0%, rgba(240,240,240,0.9) 100%);
    border-top: 2px solid rgba(102,126,234,0.2);
    backdrop-filter: blur(10px);
}

.info h3 {
    margin: 0 0 20px 0;
    color: #333;
    font-size: 18px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.5px;
}

.info-item {
    margin-bottom: 12px;
    font-size: 15px;
    padding: 8px 0;
    font-weight: 500;
}

.info-item strong {
    color: #667eea;
    font-weight: 700;
}

/* 滚动条样式 */
.messages::-webkit-scrollbar {
    width: 12px;
}

.messages::-webkit-scrollbar-track {
    background: rgba(255,255,255,0.3);
    border-radius: 6px;
    backdrop-filter: blur(5px);
}

.messages::-webkit-scrollbar-thumb {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    border-radius: 6px;
    border: 2px solid rgba(255,255,255,0.3);
}

.messages::-webkit-scrollbar-thumb:hover {
    background: linear-gradient(135deg, #5a6fd8 0%, #6a4190 100%);
}

/* 加载动画 */
.loading-dots {
    display: inline-flex;
    gap: 6px;
    margin-right: 12px;
}

.loading-dots span {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #667eea;
    animation: loading-dots 1.4s infinite ease-in-out both;
    box-shadow: 0 2px 4px rgba(0,0,0,0.2);
}

.loading-dots span:nth-child(1) {
    animation-delay: -0.32s;
}

.loading-dots span:nth-child(2) {
    animation-delay: -0.16s;
}

@keyframes loading-dots {
    0%, 80%, 100% {
        transform: scale(0);
        opacity: 0.5;
    }
    40% {
        transform: scale(1);
        opacity: 1;
    }
}

/* 响应式设计 */
@media (max-width: 1200px) {
    .chat-main {
        width: calc(100% - 250px);
    }
    
    .messages {
        padding: 30px 40px;
    }
    
    .message-form {
        padding: 24px 40px;
    }
    
    .info {
        padding: 24px 40px;
    }
}

@media (max-width: 768px) {
    .message-app {
        max-width: 100%;
        margin: 0;
        padding: 0;
        border-radius: 0;
    }
    
    .chat-layout {
        flex-direction: column;
        margin: 0;
        border-radius: 0;
    }
    
    .conversation-history {
        width: 100%;
        height: 200px;
        min-width: auto;
        border-right: none;
        border-bottom: 1px solid #e0e0e0;
    }
    
    .chat-main {
        height: calc(100vh - 200px);
        width: 100%;
    }
    
    .form-row {
        flex-direction: column;
        gap: 16px;
    }
    
    .form-row input,
    .form-row select,
    .thinking-toggle {
        min-width: auto;
        width: 100%;
    }
    
    .message {
        max-width: 95%;
        padding: 20px 24px;
    }
    
    .messages {
        padding: 20px 24px;
    }
    
    .message-form {
        padding: 20px 24px;
    }
    
    .info {
        padding: 20px 24px;
    }
    
    .chat-header {
        padding: 20px 24px;
    }
}

@media (max-width: 480px) {
    .chat-header {
        padding: 16px 20px;
    }
    
    .messages {
        padding: 16px 20px;
    }
    
    .message-form {
        padding: 16px 20px;
    }
    
    .info {
        padding: 16px 20px;
    }
    
    .message {
        padding: 16px 20px;
        margin-bottom: 24px;
    }
    
    .form-row input,
    .form-row select,
    .thinking-toggle,
    .form-row button {
        padding: 16px 20px;
    }
}
</style>

