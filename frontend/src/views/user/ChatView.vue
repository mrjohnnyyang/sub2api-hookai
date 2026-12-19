<template>
  <AppLayout>
    <div
      data-testid="native-chat-studio"
      class="relative flex h-[calc(100vh-8.5rem)] min-h-[560px] overflow-hidden rounded-2xl border border-gray-200/80 bg-white shadow-sm dark:border-dark-700/80 dark:bg-dark-900"
      @dragenter.prevent="handleDragEnter"
      @dragover.prevent="handleDragOver"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDrop"
    >
      <!-- Drag & Drop Overlay -->
      <div
        v-if="isDraggingFiles"
        class="pointer-events-none absolute inset-0 z-40 flex flex-col items-center justify-center rounded-2xl border-2 border-dashed border-primary-500 bg-primary-50/90 backdrop-blur-sm dark:bg-primary-950/85"
      >
        <div class="mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary-600 text-white shadow-lg">
          <Icon name="upload" size="lg" />
        </div>
        <div class="text-base font-bold text-primary-900 dark:text-primary-100">松开即可上传图片或文档</div>
        <div class="mt-1 text-xs text-primary-700 dark:text-primary-300">
          支持图片识图/改图，以及 PDF / Word (.docx) / Excel (.xlsx) / CSV / Markdown / 代码文件浏览器端解析
        </div>
      </div>

      <!-- Left Sidebar: Session History -->
      <aside
        class="hidden w-64 shrink-0 flex-col border-r border-gray-200/80 bg-gray-50/70 dark:border-dark-800 dark:bg-dark-950/50 lg:flex"
      >
        <div class="space-y-2 border-b border-gray-200/70 p-3 dark:border-dark-800">
          <button
            type="button"
            @click="createNewSession()"
            class="flex w-full items-center justify-center gap-2 rounded-xl bg-primary-600 px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700"
          >
            <Icon name="plus" size="sm" />
            <span>{{ t('chatStudio.newSession') }}</span>
          </button>

          <!-- Search history -->
          <div class="relative">
            <Icon name="search" size="xs" class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-400" />
            <input
              v-model="sessionSearch"
              type="text"
              placeholder="搜索历史会话…"
              class="w-full rounded-lg border border-gray-200 bg-white py-1.5 pl-8 pr-7 text-xs text-gray-700 placeholder-gray-400 focus:border-primary-500 focus:outline-none dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200"
            />
            <button
              v-if="sessionSearch"
              type="button"
              @click="sessionSearch = ''"
              class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
        </div>

        <div class="flex-1 space-y-1 overflow-y-auto p-2">
          <div
            v-if="filteredSessions.length === 0"
            class="px-3 py-8 text-center text-xs text-gray-400 dark:text-dark-500"
          >
            {{ sessionSearch ? '没有匹配的会话' : t('chatStudio.emptyHistory') }}
          </div>
          <div
            v-for="sess in filteredSessions"
            :key="sess.id"
            @click="selectSession(sess.id)"
            @dblclick.stop="startRenameSession(sess)"
            class="group flex cursor-pointer items-center gap-2 rounded-xl px-2.5 py-2 text-left transition"
            :class="
              sess.id === currentSessionId
                ? 'bg-white text-gray-900 shadow-sm ring-1 ring-gray-200/80 dark:bg-dark-800 dark:text-white dark:ring-dark-700'
                : 'text-gray-600 hover:bg-gray-100/80 dark:text-dark-300 dark:hover:bg-dark-800/50'
            "
          >
            <span
              class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-[11px] font-semibold"
              :class="modeBadgeClass(sess.mode)"
            >
              {{ modeShortLabel(sess.mode) }}
            </span>

            <div class="min-w-0 flex-1">
              <input
                v-if="renamingSessionId === sess.id"
                v-model="renamingTitle"
                type="text"
                @click.stop
                @keydown.enter.stop.prevent="commitRenameSession(sess)"
                @keydown.esc.stop="renamingSessionId = null"
                @blur="commitRenameSession(sess)"
                class="w-full rounded border border-primary-400 bg-white px-1.5 py-0.5 text-xs font-medium text-gray-900 focus:outline-none dark:bg-dark-900 dark:text-white"
              />
              <template v-else>
                <div class="flex items-center gap-1 truncate text-xs font-medium">
                  <span v-if="sess.pinned" class="shrink-0 text-[10px]" title="已置顶">📌</span>
                  <span class="truncate">{{ sess.title }}</span>
                </div>
                <div class="truncate text-[10px] text-gray-400 dark:text-dark-500">
                  {{ sess.model || '-' }}
                </div>
              </template>
            </div>

            <div
              v-if="renamingSessionId !== sess.id"
              class="flex shrink-0 items-center gap-0.5 opacity-0 transition group-hover:opacity-100"
            >
              <button
                type="button"
                @click.stop="togglePinSession(sess)"
                class="rounded p-1 text-gray-400 hover:bg-gray-200/70 hover:text-amber-500 dark:hover:bg-dark-700"
                :title="sess.pinned ? '取消置顶' : '置顶会话'"
              >
                <span class="block text-[10px] leading-none">{{ sess.pinned ? '★' : '☆' }}</span>
              </button>
              <button
                type="button"
                @click.stop="startRenameSession(sess)"
                class="rounded p-1 text-gray-400 hover:bg-gray-200/70 hover:text-gray-700 dark:hover:bg-dark-700 dark:hover:text-white"
                title="重命名"
              >
                <Icon name="edit" size="xs" />
              </button>
              <button
                type="button"
                @click.stop="removeSession(sess.id)"
                class="rounded p-1 text-gray-400 hover:bg-red-50 hover:text-red-500 dark:hover:bg-red-950/30"
                :title="t('common.delete')"
              >
                <Icon name="trash" size="xs" />
              </button>
            </div>
          </div>
        </div>
      </aside>

      <!-- Mobile History Drawer -->
      <Teleport to="body">
        <div
          v-if="mobileHistoryOpen"
          class="fixed inset-0 z-50 flex lg:hidden"
          @click.self="mobileHistoryOpen = false"
        >
          <div class="fixed inset-0 bg-black/40" @click="mobileHistoryOpen = false" />
          <div class="relative z-10 flex w-72 max-w-[82vw] flex-col bg-white shadow-xl dark:bg-dark-900">
            <div class="flex items-center justify-between border-b border-gray-200 px-3 py-3 dark:border-dark-800">
              <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('chatStudio.history') }}</span>
              <button type="button" @click="mobileHistoryOpen = false" class="rounded p-1 text-gray-500">
                <Icon name="x" size="sm" />
              </button>
            </div>
            <div class="space-y-2 p-3">
              <button
                type="button"
                @click="createNewSession(); mobileHistoryOpen = false"
                class="flex w-full items-center justify-center gap-2 rounded-xl bg-primary-600 px-3 py-2 text-sm font-medium text-white"
              >
                <Icon name="plus" size="sm" />
                <span>{{ t('chatStudio.newSession') }}</span>
              </button>
              <input
                v-model="sessionSearch"
                type="text"
                placeholder="搜索历史会话…"
                class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-1.5 text-xs text-gray-700 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
              />
            </div>
            <div class="flex-1 space-y-1 overflow-y-auto px-2 pb-4">
              <div
                v-for="sess in filteredSessions"
                :key="sess.id"
                @click="selectSession(sess.id); mobileHistoryOpen = false"
                class="flex cursor-pointer items-center gap-2 rounded-xl px-2.5 py-2"
                :class="sess.id === currentSessionId ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'text-gray-700 dark:text-dark-300'"
              >
                <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-[11px] font-semibold" :class="modeBadgeClass(sess.mode)">
                  {{ modeShortLabel(sess.mode) }}
                </span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-medium">
                    <span v-if="sess.pinned" class="mr-1 text-[10px]">📌</span>{{ sess.title }}
                  </div>
                </div>
                <button type="button" @click.stop="removeSession(sess.id)" class="p-1 text-gray-400 hover:text-red-500">
                  <Icon name="trash" size="xs" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Main Workspace -->
      <div class="relative flex min-w-0 flex-1 flex-col">
        <!-- Top Control Bar -->
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200/80 bg-white/90 px-3 py-2.5 dark:border-dark-800 dark:bg-dark-900/90 sm:px-4">
          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="mobileHistoryOpen = true"
              class="inline-flex items-center justify-center rounded-lg border border-gray-200 p-1.5 text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:text-dark-300 lg:hidden"
              :title="t('chatStudio.history')"
            >
              <Icon name="menu" size="sm" />
            </button>

            <!-- Mode Tabs -->
            <div class="inline-flex rounded-xl bg-gray-100 p-0.5 dark:bg-dark-800">
              <button
                type="button"
                @click="switchMode('chat')"
                class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium transition sm:px-3"
                :class="
                  activeMode === 'chat'
                    ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                    : 'text-gray-600 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                "
              >
                <Icon name="chat" size="xs" />
                <span>{{ t('chatStudio.modeChat') }}</span>
              </button>
              <button
                type="button"
                :disabled="!hasImageCapability"
                @click="switchMode('image')"
                :title="hasImageCapability ? '' : t('chatStudio.imageUnsupportedHint')"
                class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium transition disabled:cursor-not-allowed disabled:opacity-40 sm:px-3"
                :class="
                  activeMode === 'image'
                    ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                    : 'text-gray-600 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                "
              >
                <Icon name="sparkles" size="xs" />
                <span>{{ t('chatStudio.modeImage') }}</span>
              </button>
              <button
                type="button"
                @click="switchMode('ppt')"
                class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium transition sm:px-3"
                :class="
                  activeMode === 'ppt'
                    ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                    : 'text-gray-600 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                "
              >
                <Icon name="document" size="xs" />
                <span>{{ t('chatStudio.modePpt') }}</span>
              </button>
            </div>
          </div>

          <!-- Key & Model Selectors + Export MD -->
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex items-center gap-1.5">
              <Icon name="key" size="xs" class="text-gray-400" />
              <select
                v-model="selectedKeyId"
                :disabled="keysLoading || availableKeys.length === 0"
                class="max-w-[160px] truncate rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs font-medium text-gray-800 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-dark-100 sm:max-w-[200px]"
              >
                <option v-if="availableKeys.length === 0" :value="null">
                  {{ t('chatStudio.noActiveKeys') }}
                </option>
                <option v-for="k in availableKeys" :key="k.id" :value="k.id">
                  {{ k.name }}{{ k.group?.name ? ` (${k.group.name})` : '' }}
                </option>
              </select>
            </div>

            <div class="flex items-center gap-1">
              <select
                v-model="selectedModel"
                :disabled="modelsLoading || activeModelOptions.length === 0"
                class="max-w-[180px] truncate rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs font-medium text-gray-800 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-dark-100 sm:max-w-[230px]"
              >
                <option v-if="modelsLoading" value="">{{ t('chatStudio.loadingModels') }}</option>
                <option v-else-if="activeModelOptions.length === 0" value="">
                  {{ t('chatStudio.noAllowedModels') }}
                </option>
                <option v-for="m in activeModelOptions" :key="m" :value="m">
                  {{ m }}
                </option>
              </select>
              <button
                type="button"
                @click="refreshModels"
                :disabled="modelsLoading || !selectedKey"
                :title="t('chatStudio.refreshModels')"
                class="rounded-lg border border-gray-200 p-1.5 text-gray-500 transition hover:bg-gray-100 disabled:opacity-40 dark:border-dark-700 dark:text-dark-400 dark:hover:bg-dark-800"
              >
                <Icon name="refresh" size="xs" :class="{ 'animate-spin': modelsLoading }" />
              </button>
              <button
                v-if="currentMessages.length > 0"
                type="button"
                @click="exportCurrentSessionMarkdown"
                title="导出当前会话为 Markdown"
                class="inline-flex items-center gap-1 rounded-lg border border-gray-200 px-2 py-1.5 text-xs text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:text-dark-300 dark:hover:bg-dark-800"
              >
                <Icon name="download" size="xs" />
                <span class="hidden sm:inline">导出 MD</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Collapsible System Prompt & Preset Library Panel -->
        <div
          v-if="showSystemPrompt"
          class="border-b border-gray-200/70 bg-gray-50/70 px-4 py-3 dark:border-dark-800 dark:bg-dark-950/40"
        >
          <div class="mx-auto max-w-4xl space-y-2.5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="text-xs font-semibold text-gray-700 dark:text-dark-200">角色与系统提示词预设</span>
              <div class="flex items-center gap-2">
                <button
                  v-if="systemPrompt.trim()"
                  type="button"
                  @click="saveCurrentAsPreset"
                  class="rounded-md border border-primary-200 bg-primary-50 px-2 py-0.5 text-[11px] font-medium text-primary-700 hover:bg-primary-100 dark:border-primary-800 dark:bg-primary-950/40 dark:text-primary-300"
                >
                  + 存为我的预设
                </button>
                <button
                  v-if="systemPrompt.trim()"
                  type="button"
                  @click="systemPrompt = ''"
                  class="text-[11px] text-gray-400 hover:text-gray-600 dark:hover:text-dark-200"
                >
                  清空
                </button>
                <button
                  type="button"
                  @click="showSystemPrompt = false"
                  class="rounded p-1 text-gray-400 hover:text-gray-600 dark:hover:text-dark-200"
                >
                  <Icon name="x" size="xs" />
                </button>
              </div>
            </div>

            <div class="flex flex-wrap gap-1.5">
              <div
                v-for="preset in allPromptPresets"
                :key="preset.id"
                class="inline-flex items-center overflow-hidden rounded-full border text-[11px] transition"
                :class="
                  systemPrompt.trim() === preset.prompt.trim()
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-950/40 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-600 hover:border-primary-300 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200'
                "
              >
                <button
                  type="button"
                  @click="applyPromptPreset(preset)"
                  class="px-2.5 py-1 font-medium"
                >
                  {{ preset.title }}
                </button>
                <button
                  v-if="!preset.builtIn"
                  type="button"
                  @click.stop="removeCustomPreset(preset.id)"
                  class="pr-2 text-gray-400 hover:text-red-500"
                  title="删除预设"
                >
                  ×
                </button>
              </div>
            </div>

            <textarea
              v-model="systemPrompt"
              rows="2"
              :placeholder="t('chatStudio.systemPromptPlaceholder')"
              class="w-full resize-none rounded-xl border border-gray-200 bg-white px-3 py-2 text-xs text-gray-800 focus:border-primary-500 focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-dark-100"
            />
          </div>
        </div>

        <!-- Model Error Banner -->
        <div
          v-if="modelsError"
          class="flex items-center justify-between gap-2 border-b border-red-200 bg-red-50 px-4 py-2 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/40 dark:text-red-300"
        >
          <span>{{ modelsError }}</span>
          <button type="button" @click="refreshModels" class="underline">{{ t('common.refresh') }}</button>
        </div>

        <!-- Messages Stage -->
        <div
          ref="messagesContainerRef"
          @scroll="handleMessagesScroll"
          @click="handleMessageAreaClick"
          class="min-h-0 flex-1 overflow-y-auto px-3 py-5 sm:px-6"
        >
          <!-- No API Key Empty State with One-Click Key Creation -->
          <div
            v-if="!keysLoading && availableKeys.length === 0"
            class="mx-auto flex h-full max-w-md flex-col items-center justify-center text-center"
          >
            <div class="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary-50 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
              <Icon name="key" size="lg" />
            </div>
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('chatStudio.noKeyTitle') }}
            </h2>
            <p class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
              {{ t('chatStudio.noKeyDesc') }}
            </p>
            <div
              v-if="quickKeyError"
              class="mt-3 w-full rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/40 dark:text-red-300"
            >
              {{ quickKeyError }}
            </div>
            <div class="mt-5 flex flex-wrap items-center justify-center gap-2.5">
              <button
                type="button"
                :disabled="creatingQuickKey"
                @click="quickCreateDefaultKey"
                class="inline-flex items-center gap-1.5 rounded-xl bg-primary-600 px-4 py-2.5 text-xs font-semibold text-white shadow-sm transition hover:bg-primary-700 disabled:opacity-50"
              >
                <Icon name="sparkles" size="xs" />
                <span>{{ creatingQuickKey ? '正在为你创建密钥…' : '一键创建密钥并开始对话' }}</span>
              </button>
              <router-link
                to="/keys"
                class="inline-flex items-center gap-1.5 rounded-xl border border-gray-200 bg-white px-4 py-2.5 text-xs font-medium text-gray-700 transition hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
              >
                <span>{{ t('chatStudio.goCreateKey') }}</span>
              </router-link>
            </div>
          </div>

          <!-- Welcome Screen (Empty Session) -->
          <div
            v-else-if="currentMessages.length === 0"
            class="mx-auto flex h-full max-w-2xl flex-col items-center justify-center text-center"
          >
            <div class="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-gradient-to-br from-primary-500 to-teal-500 text-white shadow-md">
              <Icon :name="activeMode === 'image' ? 'sparkles' : activeMode === 'ppt' ? 'document' : 'chat'" size="md" />
            </div>
            <h1 class="text-xl font-bold text-gray-900 dark:text-white">
              {{ welcomeTitle }}
            </h1>
            <p class="mt-2 max-w-lg text-xs leading-relaxed text-gray-500 dark:text-dark-400">
              {{ welcomeSubtitle }}
            </p>

            <div class="mt-4 flex flex-wrap items-center justify-center gap-2 text-[11px]">
              <span class="rounded-full bg-gray-100 px-2.5 py-1 text-gray-600 dark:bg-dark-800 dark:text-dark-300">
                当前密钥可用对话模型：<strong>{{ allowedModels.chatModels.length }}</strong>
              </span>
              <span
                class="rounded-full px-2.5 py-1"
                :class="
                  hasImageCapability
                    ? 'bg-violet-50 text-violet-700 dark:bg-violet-950/50 dark:text-violet-300'
                    : 'bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-500'
                "
              >
                生图模型：<strong>{{ allowedModels.imageModels.length }}</strong>
              </span>
              <span class="rounded-full bg-amber-50 px-2.5 py-1 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300">
                支持 PDF / Word / Excel 拖拽 · 代码高亮 · 公式 · HTML/SVG 预览
              </span>
            </div>

            <div class="mt-6 grid w-full grid-cols-1 gap-2.5 sm:grid-cols-2">
              <button
                v-for="(item, idx) in starterPrompts"
                :key="idx"
                type="button"
                @click="useStarterPrompt(item.prompt)"
                class="rounded-xl border border-gray-200/90 bg-gray-50/70 p-3 text-left transition hover:border-primary-400 hover:bg-white hover:shadow-sm dark:border-dark-700 dark:bg-dark-800/60 dark:hover:border-primary-500 dark:hover:bg-dark-800"
              >
                <div class="text-xs font-semibold text-gray-800 dark:text-dark-100">{{ item.title }}</div>
                <div class="mt-1 line-clamp-2 text-[11px] text-gray-500 dark:text-dark-400">{{ item.prompt }}</div>
              </button>
            </div>
          </div>

          <!-- Message List -->
          <div v-else class="mx-auto max-w-4xl space-y-5">
            <div
              v-for="(msg, msgIdx) in currentMessages"
              :key="msg.id"
              class="group/msg flex gap-3"
              :class="msg.role === 'user' ? 'justify-end' : 'justify-start'"
            >
              <!-- Assistant Avatar -->
              <div
                v-if="msg.role === 'assistant'"
                class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-teal-500 text-[11px] font-bold text-white shadow-sm"
              >
                AI
              </div>

              <!-- Message Bubble / Body -->
              <div
                class="min-w-0"
                :class="msg.role === 'user' ? 'max-w-[85%] sm:max-w-[78%]' : 'flex-1 space-y-2.5'"
              >
                <!-- User Message -->
                <template v-if="msg.role === 'user'">
                  <div
                    v-if="editingUserMsgId === msg.id"
                    class="w-[min(640px,80vw)] rounded-2xl border border-primary-400 bg-white p-3 shadow-sm dark:bg-dark-800"
                  >
                    <textarea
                      v-model="editingUserMsgText"
                      rows="3"
                      class="w-full resize-y rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-900 dark:text-white"
                    />
                    <div class="mt-2 flex items-center justify-end gap-2">
                      <button
                        type="button"
                        @click="editingUserMsgId = null"
                        class="rounded-lg border border-gray-200 px-3 py-1 text-xs text-gray-600 hover:bg-gray-50 dark:border-dark-700 dark:text-dark-300"
                      >
                        取消
                      </button>
                      <button
                        type="button"
                        :disabled="isGenerating || !editingUserMsgText.trim()"
                        @click="commitEditUserMessage(msgIdx)"
                        class="rounded-lg bg-primary-600 px-3 py-1 text-xs font-medium text-white hover:bg-primary-700 disabled:opacity-50"
                      >
                        保存并重发
                      </button>
                    </div>
                  </div>

                  <div v-else class="flex flex-col items-end">
                    <div class="rounded-2xl rounded-tr-sm bg-primary-600 px-4 py-2.5 text-sm leading-relaxed text-white shadow-sm">
                      <div v-if="msg.attachments?.length" class="mb-2 flex flex-wrap gap-2">
                        <template v-for="att in msg.attachments" :key="att.id">
                          <img
                            v-if="isImageAttachment(att)"
                            :src="att.dataUrl"
                            :alt="att.name"
                            @click="lightboxUrl = att.dataUrl"
                            class="h-20 w-20 cursor-zoom-in rounded-lg border border-white/20 object-cover"
                          />
                          <div
                            v-else
                            class="inline-flex items-center gap-1.5 rounded-lg bg-white/15 px-2.5 py-1 text-[11px] text-white"
                          >
                            <Icon name="document" size="xs" />
                            <span class="max-w-[180px] truncate font-medium">{{ att.name }}</span>
                            <span v-if="att.pageCount" class="opacity-80">· {{ att.pageCount }}页</span>
                            <span v-else-if="att.sheetCount" class="opacity-80">· {{ att.sheetCount }}表</span>
                            <span v-else-if="att.sizeBytes" class="opacity-80">· {{ formatFileSize(att.sizeBytes) }}</span>
                          </div>
                        </template>
                      </div>
                      <div class="whitespace-pre-wrap break-words">{{ msg.content }}</div>
                    </div>

                    <div
                      v-if="!isGenerating"
                      class="mt-1 flex items-center gap-1.5 text-[11px] text-gray-400 opacity-0 transition group-hover/msg:opacity-100 dark:text-dark-500"
                    >
                      <button
                        type="button"
                        @click="startEditUserMessage(msg)"
                        class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
                      >
                        <Icon name="edit" size="xs" />
                        <span>编辑重发</span>
                      </button>
                      <button
                        type="button"
                        @click="copyText(msg.content, msg.id)"
                        class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
                      >
                        <Icon :name="copiedMsgId === msg.id ? 'check' : 'copy'" size="xs" />
                        <span>{{ copiedMsgId === msg.id ? '已复制' : '复制' }}</span>
                      </button>
                    </div>
                  </div>
                </template>

                <!-- Assistant Message -->
                <template v-else>
                  <details
                    v-if="msg.reasoning"
                    :open="isGenerating && msg.id === activeAssistantMsgId && !msg.content"
                    class="rounded-xl border border-gray-200/80 bg-gray-50/80 px-3.5 py-2 text-xs dark:border-dark-700/80 dark:bg-dark-800/50"
                  >
                    <summary class="flex cursor-pointer list-none items-center gap-2 font-medium text-gray-600 dark:text-dark-300">
                      <Icon name="brain" size="xs" class="text-primary-500" />
                      <span>
                        {{ isGenerating && msg.id === activeAssistantMsgId && !msg.content ? '正在深度思考…' : '已深度思考' }}
                        <template v-if="msg.reasoningMs">（{{ (msg.reasoningMs / 1000).toFixed(1) }}s）</template>
                      </span>
                    </summary>
                    <div class="mt-2 max-h-60 overflow-y-auto border-t border-gray-200/70 pt-2 whitespace-pre-wrap break-words leading-relaxed text-gray-500 dark:border-dark-700/70 dark:text-dark-400">
                      {{ msg.reasoning }}
                    </div>
                  </details>

                  <div
                    v-if="isGenerating && msg.id === activeAssistantMsgId && !msg.content && !msg.generatedImages?.length && !msg.pptDeck"
                    class="inline-flex items-center gap-2 rounded-xl border border-gray-200/80 bg-gray-50 px-3.5 py-2 text-xs text-gray-600 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300"
                  >
                    <span class="h-2 w-2 animate-pulse rounded-full bg-primary-500" />
                    <span>{{ liveStatusText || '正在生成回复…' }}</span>
                  </div>

                  <div
                    v-if="msg.content"
                    class="chat-markdown prose prose-sm max-w-none break-words text-gray-800 dark:prose-invert dark:text-dark-100"
                    v-html="renderMarkdownCached(msg.id, msg.content)"
                  />

                  <div v-if="msg.generatedImages?.length" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <div
                      v-for="(img, idx) in msg.generatedImages"
                      :key="idx"
                      class="overflow-hidden rounded-2xl border border-gray-200 bg-gray-50 dark:border-dark-700 dark:bg-dark-800"
                    >
                      <img
                        :src="img.dataUrl"
                        alt="generated image"
                        @click="lightboxUrl = img.dataUrl"
                        class="max-h-[420px] w-full cursor-zoom-in object-contain bg-checkered"
                      />
                      <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-200/80 px-3 py-2 text-[11px] text-gray-500 dark:border-dark-700 dark:text-dark-400">
                        <span class="truncate">
                          {{ img.model }} · {{ img.size }}
                          <template v-if="img.elapsedMs"> · {{ (img.elapsedMs / 1000).toFixed(1) }}s</template>
                        </span>
                        <div class="flex shrink-0 items-center gap-1.5">
                          <button
                            v-if="hasImageCapability"
                            type="button"
                            @click="useImageAsReference(img)"
                            class="inline-flex items-center gap-1 rounded-lg border border-violet-200 bg-violet-50 px-2.5 py-1 text-[11px] font-medium text-violet-700 transition hover:bg-violet-100 dark:border-violet-800 dark:bg-violet-950/40 dark:text-violet-300"
                          >
                            <Icon name="sparkles" size="xs" />
                            <span>继续改图</span>
                          </button>
                          <button
                            type="button"
                            @click="downloadImage(img.dataUrl, idx)"
                            class="inline-flex items-center gap-1 rounded-lg bg-primary-600 px-2.5 py-1 text-[11px] font-medium text-white hover:bg-primary-700"
                          >
                            <Icon name="download" size="xs" />
                            <span>下载 PNG</span>
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>

                  <PptPreviewCard
                    v-if="msg.pptDeck"
                    :deck="msg.pptDeck"
                    :can-edit-with-ai="!isGenerating && Boolean(selectedKey && allowedModels.chatModels.length)"
                    :can-illustrate="!isGenerating && Boolean(selectedKey && hasImageCapability)"
                    :busy-slide-index="pptBusyMsgId === msg.id ? pptBusySlideIndex : null"
                    :busy-action="pptBusyMsgId === msg.id ? pptBusyAction : null"
                    @update:deck="handleDeckUpdate(msg, $event)"
                    @regenerate-slide="handleRegeneratePptSlide(msg, $event)"
                    @illustrate-slide="handleIllustratePptSlide(msg, $event)"
                  />

                  <div
                    v-if="msg.error"
                    class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/40 dark:text-red-300"
                  >
                    <div class="font-medium">请求失败</div>
                    <div class="mt-0.5 break-all opacity-90">{{ msg.error }}</div>
                  </div>

                  <div
                    v-if="!isGenerating || msg.id !== activeAssistantMsgId"
                    class="flex flex-wrap items-center gap-2 pt-0.5 text-[11px] text-gray-400 dark:text-dark-500"
                  >
                    <span v-if="msg.model" class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] text-gray-500 dark:bg-dark-800 dark:text-dark-400">
                      {{ msg.model }}
                    </span>
                    <span v-if="formatTelemetry(msg)" class="font-mono text-[10px] text-gray-400 dark:text-dark-500">
                      {{ formatTelemetry(msg) }}
                    </span>
                    <button
                      v-if="msg.content"
                      type="button"
                      @click="copyText(msg.content, msg.id)"
                      class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 transition hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
                    >
                      <Icon :name="copiedMsgId === msg.id ? 'check' : 'copy'" size="xs" />
                      <span>{{ copiedMsgId === msg.id ? '已复制' : '复制' }}</span>
                    </button>
                    <button
                      v-if="!isGenerating && selectedKey"
                      type="button"
                      @click="regenerateAssistantMessage(msgIdx)"
                      title="使用当前顶部所选模型重新生成本条回复"
                      class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 transition hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
                    >
                      <Icon name="refresh" size="xs" />
                      <span>重新生成</span>
                    </button>
                  </div>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- Floating Scroll-to-Bottom Button -->
        <button
          v-if="!isUserNearBottom && currentMessages.length > 0"
          type="button"
          @click="scrollToBottom(true)"
          class="absolute bottom-32 left-1/2 z-20 inline-flex -translate-x-1/2 items-center gap-1 rounded-full border border-gray-200 bg-white/95 px-3 py-1.5 text-xs font-medium text-gray-700 shadow-lg backdrop-blur transition hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800/95 dark:text-dark-100"
        >
          <Icon name="arrowDown" size="xs" />
          <span>回到底部</span>
        </button>

        <!-- Bottom Composer -->
        <div class="border-t border-gray-200/80 bg-white px-3 py-3 dark:border-dark-800 dark:bg-dark-900 sm:px-5">
          <div class="mx-auto max-w-4xl">
            <div
              v-if="parsingFileText || fileParseError"
              class="mb-2 flex items-center justify-between rounded-xl px-3 py-1.5 text-xs"
              :class="
                fileParseError
                  ? 'border border-red-200 bg-red-50 text-red-700 dark:border-red-900/50 dark:bg-red-950/40 dark:text-red-300'
                  : 'border border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-900/50 dark:bg-primary-950/40 dark:text-primary-300'
              "
            >
              <span>{{ fileParseError || parsingFileText }}</span>
              <button v-if="fileParseError" type="button" @click="fileParseError = ''" class="ml-2">
                <Icon name="x" size="xs" />
              </button>
            </div>

            <div v-if="pendingAttachments.length > 0" class="mb-2 flex flex-wrap gap-2">
              <div
                v-for="att in pendingAttachments"
                :key="att.id"
                class="group relative"
              >
                <template v-if="isImageAttachment(att)">
                  <div class="h-14 w-14 overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
                    <img :src="att.dataUrl" :alt="att.name" class="h-full w-full object-cover" />
                  </div>
                </template>
                <template v-else>
                  <div class="flex h-14 max-w-[220px] items-center gap-2 rounded-xl border border-gray-200 bg-gray-50 px-2.5 pr-6 text-xs dark:border-dark-700 dark:bg-dark-800">
                    <Icon name="document" size="sm" class="shrink-0 text-primary-500" />
                    <div class="min-w-0">
                      <div class="truncate font-medium text-gray-800 dark:text-dark-100">{{ att.name }}</div>
                      <div class="text-[10px] text-gray-400 dark:text-dark-400">
                        <template v-if="att.pageCount">{{ att.pageCount }} 页 PDF</template>
                        <template v-else-if="att.sheetCount">{{ att.sheetCount }} 个工作表</template>
                        <template v-else>{{ formatFileSize(att.sizeBytes) || '文档' }}</template>
                      </div>
                    </div>
                  </div>
                </template>
                <button
                  type="button"
                  @click="removeAttachment(att.id)"
                  class="absolute -right-1.5 -top-1.5 flex h-5 w-5 items-center justify-center rounded-full bg-gray-900 text-white shadow hover:bg-red-600"
                >
                  <Icon name="x" size="xs" />
                </button>
              </div>
            </div>

            <div class="rounded-2xl border border-gray-200 bg-gray-50/70 px-3 pb-2.5 pt-2.5 shadow-sm transition focus-within:border-primary-500 focus-within:bg-white dark:border-dark-700 dark:bg-dark-800/70 dark:focus-within:bg-dark-800">
              <div v-if="activeMode === 'chat' && toolOverride" class="mb-2 flex items-center gap-2">
                <span
                  class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-[11px] font-medium"
                  :class="
                    toolOverride === 'image'
                      ? 'bg-violet-100 text-violet-700 dark:bg-violet-950/60 dark:text-violet-300'
                      : 'bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300'
                  "
                >
                  <Icon :name="toolOverride === 'image' ? 'sparkles' : 'document'" size="xs" />
                  <span>{{ toolOverride === 'image' ? '本轮模式：对话内生图 / 改图' : '本轮模式：基于当前对话生成 PPT' }}</span>
                  <button type="button" @click="toolOverride = null" class="ml-0.5 hover:opacity-70">×</button>
                </span>
              </div>

              <textarea
                ref="textareaRef"
                v-model="inputText"
                rows="1"
                :disabled="availableKeys.length === 0 || isGenerating"
                :placeholder="composerPlaceholder"
                @keydown="handleComposerKeydown"
                @paste="handlePaste"
                @input="autoResizeTextarea"
                class="max-h-44 min-h-[42px] w-full resize-none bg-transparent px-1 py-0.5 text-sm leading-relaxed text-gray-900 placeholder-gray-400 focus:outline-none disabled:opacity-50 dark:text-white dark:placeholder-dark-500"
              />

              <div class="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-gray-200/60 pt-2 dark:border-dark-700/60">
                <div class="flex flex-wrap items-center gap-1.5">
                  <button
                    type="button"
                    @click="fileInputRef?.click()"
                    :disabled="isGenerating"
                    title="上传图片或文档（支持 PDF / Word / Excel / CSV / Markdown / 代码，也可直接拖入页面）"
                    class="inline-flex items-center gap-1 rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:border-gray-300 hover:bg-gray-100 disabled:opacity-40 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-dark-700"
                  >
                    <Icon name="upload" size="xs" />
                    <span>{{ effectiveActionMode === 'image' ? '参考图' : '传图/文档' }}</span>
                  </button>
                  <input
                    ref="fileInputRef"
                    type="file"
                    :accept="ACCEPTED_FILE_EXTENSIONS"
                    multiple
                    class="hidden"
                    @change="handleFileSelect"
                  />

                  <template v-if="activeMode === 'chat' && !toolOverride">
                    <select
                      v-model="reasoningEffort"
                      :title="t('chatStudio.reasoningEffort')"
                      class="rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 focus:border-primary-500 focus:outline-none dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
                    >
                      <option value="">{{ t('chatStudio.effortDefault') }}</option>
                      <option value="none">{{ t('chatStudio.effortNone') }}</option>
                      <option value="low">{{ t('chatStudio.effortLow') }}</option>
                      <option value="medium">{{ t('chatStudio.effortMedium') }}</option>
                      <option value="high">{{ t('chatStudio.effortHigh') }}</option>
                    </select>

                    <button
                      type="button"
                      @click="showSystemPrompt = !showSystemPrompt"
                      class="inline-flex items-center gap-1 rounded-full border px-2.5 py-1 text-xs font-medium transition"
                      :class="
                        systemPrompt.trim()
                          ? 'border-primary-400 bg-primary-50 text-primary-700 dark:border-primary-500/60 dark:bg-primary-950/40 dark:text-primary-300'
                          : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-100 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-dark-700'
                      "
                    >
                      <Icon name="cog" size="xs" />
                      <span>提示词</span>
                    </button>

                    <button
                      v-if="hasImageCapability"
                      type="button"
                      :disabled="isGenerating"
                      @click="toolOverride = 'image'"
                      title="无需切 Tab，本轮直接在当前对话里画图或改图"
                      class="inline-flex items-center gap-1 rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:border-violet-300 hover:bg-violet-50 hover:text-violet-700 disabled:opacity-40 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-violet-950/30"
                    >
                      <Icon name="sparkles" size="xs" />
                      <span>画图</span>
                    </button>

                    <button
                      type="button"
                      :disabled="isGenerating"
                      @click="handleInChatPptClick"
                      :title="currentMessages.length > 0 ? '把当前讨论内容直接转成 PPT（可继续补充页数/重点）' : '本轮直接生成 PPT'"
                      class="inline-flex items-center gap-1 rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:border-amber-300 hover:bg-amber-50 hover:text-amber-700 disabled:opacity-40 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-amber-950/30"
                    >
                      <Icon name="document" size="xs" />
                      <span>{{ currentMessages.length > 0 ? '转成 PPT' : '做 PPT' }}</span>
                    </button>
                  </template>

                  <template v-else-if="effectiveActionMode === 'image'">
                    <select
                      v-model="imageSize"
                      class="rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 focus:border-primary-500 focus:outline-none dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
                    >
                      <option value="1024x1024">1:1 方形</option>
                      <option value="1536x1024">3:2 横图</option>
                      <option value="1024x1536">2:3 竖图</option>
                    </select>
                    <select
                      v-model="imageQuality"
                      class="rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 focus:border-primary-500 focus:outline-none dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
                    >
                      <option value="high">高清</option>
                      <option value="medium">标准</option>
                    </select>
                  </template>

                  <template v-else-if="effectiveActionMode === 'ppt'">
                    <select
                      v-model="pptTheme"
                      class="rounded-full border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 focus:border-primary-500 focus:outline-none dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
                    >
                      <option v-for="th in pptThemeList" :key="th.id" :value="th.id">{{ th.nameZh }}</option>
                    </select>
                    <button
                      v-if="hasImageCapability"
                      type="button"
                      @click="pptAutoIllustrate = !pptAutoIllustrate"
                      class="inline-flex items-center gap-1 rounded-full border px-2.5 py-1 text-xs font-medium transition"
                      :class="
                        pptAutoIllustrate
                          ? 'border-primary-400 bg-primary-50 text-primary-700 dark:border-primary-500/60 dark:bg-primary-950/40 dark:text-primary-300'
                          : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-100 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-dark-700'
                      "
                    >
                      <Icon name="sparkles" size="xs" />
                      <span>{{ t('chatStudio.pptAutoImage') }}</span>
                    </button>
                  </template>
                </div>

                <button
                  v-if="isGenerating"
                  type="button"
                  @click="stopGeneration"
                  class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full bg-red-600 px-3.5 text-xs font-medium text-white shadow-sm transition hover:bg-red-700"
                >
                  <Icon name="x" size="xs" />
                  <span>停止</span>
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="!canSubmit"
                  @click="handleSubmit()"
                  class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full bg-primary-600 px-3.5 text-xs font-medium text-white shadow-sm transition hover:bg-primary-700 disabled:cursor-not-allowed disabled:opacity-40"
                >
                  <Icon name="arrowUp" size="xs" />
                  <span>{{ t('chatStudio.send') }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Image Lightbox -->
    <Teleport to="body">
      <div
        v-if="lightboxUrl"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-4"
        @click.self="lightboxUrl = null"
      >
        <div class="relative max-h-[92vh] max-w-[92vw]">
          <img :src="lightboxUrl" alt="preview" class="max-h-[88vh] max-w-[90vw] rounded-xl object-contain shadow-2xl" />
          <div class="mt-3 flex items-center justify-center gap-3">
            <button
              type="button"
              @click="downloadImage(lightboxUrl, 0)"
              class="rounded-lg bg-primary-600 px-4 py-1.5 text-xs font-medium text-white hover:bg-primary-700"
            >
              下载原图
            </button>
            <button
              type="button"
              @click="lightboxUrl = null"
              class="rounded-lg bg-white/15 px-4 py-1.5 text-xs font-medium text-white hover:bg-white/25"
            >
              关闭
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Live HTML / SVG / Mermaid Sandbox Preview Modal -->
    <ArtifactPreviewModal
      :open="previewModal.open"
      :lang="previewModal.lang"
      :code="previewModal.code"
      @close="previewModal.open = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { keysAPI } from '@/api/keys'
import { userGroupsAPI } from '@/api/groups'
import { useAuthStore } from '@/stores/auth'
import type { ApiKey } from '@/types'
import PptPreviewCard from './chat/PptPreviewCard.vue'
import ArtifactPreviewModal from './chat/ArtifactPreviewModal.vue'
import { renderMarkdownCached, renderMermaidInContainer } from './chat/markdown'
import {
  ACCEPTED_FILE_EXTENSIONS,
  formatFileSize,
  isImageAttachment,
  parseAttachmentFile,
  sessionToMarkdown,
} from './chat/fileParser'
import {
  deleteSession as removeStoredSession,
  loadCustomPresets,
  loadSessions,
  saveCustomPresets,
  saveSession,
  sortSessions,
} from './chat/storage'
import { BUILTIN_PROMPT_PRESETS } from './chat/presets'
import {
  buildConversationTranscript,
  fetchAllowedModels,
  generateOrEditImage,
  generatePptDeck,
  illustrateSinglePptSlide,
  regenerateSinglePptSlide,
  streamChatCompletion,
} from './chat/api'
import {
  PPT_THEMES,
  type AllowedModelsResult,
  type ChatAttachment,
  type ChatMessage,
  type ChatMode,
  type ChatSession,
  type EffortLevel,
  type GeneratedImageItem,
  type ImageQuality,
  type ImageSize,
  type PptDeck,
  type PptThemeId,
  type PromptPreset,
  type ToolOverrideMode,
} from './chat/types'

const { t } = useI18n()
const route = useRoute()
const authStore = useAuthStore()

// Keys & permission-scoped models
const keysLoading = ref(true)
const availableKeys = ref<ApiKey[]>([])
const selectedKeyId = ref<number | null>(null)
const creatingQuickKey = ref(false)
const quickKeyError = ref('')

const modelsLoading = ref(false)
const modelsError = ref('')
const allowedModels = ref<AllowedModelsResult>({ all: [], chatModels: [], imageModels: [] })

// Mode & options
const activeMode = ref<ChatMode>('chat')
const toolOverride = ref<ToolOverrideMode>(null)
const selectedModel = ref('')
const reasoningEffort = ref<EffortLevel>('')
const systemPrompt = ref('')
const showSystemPrompt = ref(false)
const customPresets = ref<PromptPreset[]>([])
const imageSize = ref<ImageSize>('1024x1024')
const imageQuality = ref<ImageQuality>('high')
const pptTheme = ref<PptThemeId>('ocean')
const pptAutoIllustrate = ref(false)
const pptThemeList = Object.values(PPT_THEMES)

// Sessions & Sidebar management
const sessions = ref<ChatSession[]>([])
const currentSessionId = ref<string | null>(null)
const sessionSearch = ref('')
const renamingSessionId = ref<string | null>(null)
const renamingTitle = ref('')
const mobileHistoryOpen = ref(false)

// Composer, Drag & Drop, Attachments
const inputText = ref('')
const pendingAttachments = ref<ChatAttachment[]>([])
const isDraggingFiles = ref(false)
const parsingFileText = ref('')
const fileParseError = ref('')
let dragDepth = 0

// Streaming, Scroll & Editing
const isGenerating = ref(false)
const activeAssistantMsgId = ref<string | null>(null)
const liveStatusText = ref('')
const copiedMsgId = ref<string | null>(null)
const editingUserMsgId = ref<string | null>(null)
const editingUserMsgText = ref('')
const isUserNearBottom = ref(true)

// PPT Single-Slide AI busy state
const pptBusyMsgId = ref<string | null>(null)
const pptBusySlideIndex = ref<number | null>(null)
const pptBusyAction = ref<'regen' | 'illustrate' | null>(null)

// Lightbox & Artifact Live Preview Modal
const lightboxUrl = ref<string | null>(null)
const previewModal = reactive({
  open: false,
  lang: 'html',
  code: '',
})

const messagesContainerRef = ref<HTMLElement | null>(null)
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)

let activeAbortController: AbortController | null = null
let modelsAbortController: AbortController | null = null
let scrollRafId: number | null = null
let mermaidTimer: ReturnType<typeof setTimeout> | null = null

const userId = computed(() => authStore.user?.id ?? 'guest')

const selectedKey = computed<ApiKey | null>(() => {
  if (!selectedKeyId.value) return null
  return availableKeys.value.find((k) => k.id === selectedKeyId.value) || null
})

const hasImageCapability = computed(() => allowedModels.value.imageModels.length > 0)

const effectiveActionMode = computed<ChatMode>(() => {
  if (activeMode.value === 'chat' && toolOverride.value) return toolOverride.value
  return activeMode.value
})

const activeModelOptions = computed<string[]>(() => {
  if (activeMode.value === 'image') {
    return allowedModels.value.imageModels
  }
  return allowedModels.value.chatModels
})

const allPromptPresets = computed<PromptPreset[]>(() => [
  ...BUILTIN_PROMPT_PRESETS,
  ...customPresets.value,
])

const filteredSessions = computed<ChatSession[]>(() => {
  const q = sessionSearch.value.trim().toLowerCase()
  const sorted = sortSessions(sessions.value)
  if (!q) return sorted
  return sorted.filter(
    (s) =>
      s.title.toLowerCase().includes(q) ||
      (s.model || '').toLowerCase().includes(q) ||
      s.messages.some((m) => m.content.toLowerCase().includes(q))
  )
})

const currentSession = computed<ChatSession | null>(() => {
  if (!currentSessionId.value) return null
  return sessions.value.find((s) => s.id === currentSessionId.value) || null
})

const currentMessages = computed<ChatMessage[]>(() => currentSession.value?.messages || [])

const latestPptDeck = computed<PptDeck | null>(() => {
  const msgs = currentMessages.value
  for (let i = msgs.length - 1; i >= 0; i--) {
    if (msgs[i].pptDeck) return msgs[i].pptDeck!
  }
  return null
})

const canSubmit = computed(() => {
  if (isGenerating.value || !selectedKey.value) return false
  if (effectiveActionMode.value === 'image') {
    return Boolean(allowedModels.value.imageModels.length && (inputText.value.trim() || pendingAttachments.value.length > 0))
  }
  if (!selectedModel.value && !allowedModels.value.chatModels.length) return false
  return Boolean(inputText.value.trim() || pendingAttachments.value.length > 0)
})

const welcomeTitle = computed(() => {
  if (activeMode.value === 'image') return t('chatStudio.welcomeImageTitle')
  if (activeMode.value === 'ppt') return t('chatStudio.welcomePptTitle')
  return t('chatStudio.welcomeChatTitle')
})

const welcomeSubtitle = computed(() => {
  if (activeMode.value === 'image') return t('chatStudio.welcomeImageSubtitle')
  if (activeMode.value === 'ppt') return t('chatStudio.welcomePptSubtitle')
  return t('chatStudio.welcomeChatSubtitle')
})

const composerPlaceholder = computed(() => {
  if (effectiveActionMode.value === 'image') {
    return pendingAttachments.value.some((a) => isImageAttachment(a))
      ? '描述你想对参考图做的修改（如：换成夜景、去掉背景、改成水彩风）…'
      : t('chatStudio.placeholderImage')
  }
  if (effectiveActionMode.value === 'ppt') {
    if (activeMode.value === 'chat' && currentMessages.value.length > 0) {
      return '补充 PPT 要求（如：把刚才讨论的内容做成 12 页高层汇报 PPT），直接回车即可生成…'
    }
    return latestPptDeck.value
      ? t('chatStudio.placeholderPptEdit')
      : t('chatStudio.placeholderPpt')
  }
  return '输入消息开始对话（支持拖入图片 / PDF / Word / Excel / 代码文件），Enter 发送 / Shift+Enter 换行…'
})

const starterPrompts = computed(() => {
  if (activeMode.value === 'image') {
    return [
      { title: '产品海报级渲染', prompt: '极简北欧风格智能咖啡机产品广告摄影，柔光自然影棚布光，浅灰磨砂背景，8K 商业级质感' },
      { title: '赛博国风插画', prompt: '雨夜重庆洪崖洞赛博朋克风格插画，霓虹倒影，暖金与青蓝撞色，电影宽屏构图' },
      { title: '扁平 UI 图标', prompt: '一套清新现代的 3D 磨砂玻璃风格 AI 助手应用图标，青绿渐变，纯白干净背景' },
      { title: '上传参考图改图', prompt: '将我上传的图片背景替换为柔和日落海滩，保持主体清晰自然' },
    ]
  }
  if (activeMode.value === 'ppt') {
    return [
      { title: '15 页年度战略汇报', prompt: '帮我做一份 15 页的 2026 企业 AI 落地年度总结与 2027 战略规划 PPT，包含核心数据指标、降本增效对比与组织推进路线' },
      { title: '5 页极简产品发布', prompt: '做一份 5 页极简风格的 AI 编程助手产品发布会演示，突出核心卖点、性能对比与定价策略' },
      { title: '技术架构评审（自动页数）', prompt: '高并发 API 网关架构演进与稳定性治理方案，包含流量削峰、熔断降级、可观测性与压测数据' },
      { title: '融资商业计划书', prompt: '面向投资人的 AI SaaS 创业项目 12 页 BP：市场痛点、产品壁垒、商业模式、财务测算与融资计划' },
    ]
  }
  return [
    { title: 'HTML 动画现场预览', prompt: '写一个单文件 HTML，用 SVG 画一只鹈鹕骑着自行车沿着日落海边骑行的丝滑循环动画（代码里直接能点预览看效果）' },
    { title: 'Mermaid 架构图', prompt: '用 Mermaid 画一张高可用 AI API 网关的请求路由与熔断降级架构图，并解释关键设计' },
    { title: '公式推导展示', prompt: '用清晰直观的方式推导 Transformer 的 Scaled Dot-Product Attention 公式，说明为什么要除以根号 dk' },
    { title: '拖拽文档或代码分析', prompt: '请帮我审阅接下来贴入的代码或拖入的 PDF/Excel/Word 文档，指出核心问题并给出改进方案' },
  ]
})

function uid(prefix = 'id'): string {
  return `${prefix}_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
}

function modeShortLabel(mode: ChatMode): string {
  if (mode === 'image') return '图'
  if (mode === 'ppt') return 'P'
  return '聊'
}

function modeBadgeClass(mode: ChatMode): string {
  if (mode === 'image') return 'bg-violet-100 text-violet-700 dark:bg-violet-900/40 dark:text-violet-300'
  if (mode === 'ppt') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
  return 'bg-primary-100 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
}

function handleMessagesScroll() {
  const el = messagesContainerRef.value
  if (!el) return
  const distToBottom = el.scrollHeight - el.scrollTop - el.clientHeight
  isUserNearBottom.value = distToBottom < 90
}

function scrollToBottom(force = false) {
  if (!force && !isUserNearBottom.value) return
  if (scrollRafId !== null) return
  scrollRafId = requestAnimationFrame(() => {
    scrollRafId = null
    const el = messagesContainerRef.value
    if (el) {
      el.scrollTop = el.scrollHeight
      if (force) isUserNearBottom.value = true
    }
  })
}

function scheduleMermaidRender(delay = 220) {
  if (mermaidTimer) clearTimeout(mermaidTimer)
  mermaidTimer = setTimeout(() => {
    mermaidTimer = null
    void nextTick(() => renderMermaidInContainer(messagesContainerRef.value))
  }, delay)
}

function autoResizeTextarea() {
  const el = textareaRef.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, 176)}px`
}

function formatTelemetry(msg: ChatMessage): string {
  const parts: string[] = []
  if (msg.ttftMs && msg.ttftMs > 0) {
    parts.push(`首字 ${(msg.ttftMs / 1000).toFixed(1)}s`)
  }
  const compTokens = msg.usage?.completion_tokens
  if (compTokens && msg.elapsedMs && msg.elapsedMs > 200) {
    const genSec = Math.max(0.1, (msg.elapsedMs - (msg.ttftMs || 0)) / 1000)
    const tps = compTokens / genSec
    if (Number.isFinite(tps) && tps > 0 && tps < 2000) {
      parts.push(`${tps.toFixed(0)} tok/s`)
    }
  } else if (msg.elapsedMs && msg.elapsedMs > 0 && !msg.ttftMs) {
    parts.push(`${(msg.elapsedMs / 1000).toFixed(1)}s`)
  }
  if (msg.usage?.total_tokens) {
    parts.push(`${msg.usage.total_tokens} tokens`)
  }
  return parts.join(' · ')
}

function syncSelectedModelToAllowed() {
  const opts = activeModelOptions.value
  if (opts.length === 0) {
    selectedModel.value = ''
    return
  }
  if (!opts.includes(selectedModel.value)) {
    selectedModel.value = opts[0]
  }
}

async function refreshModels() {
  const keyObj = selectedKey.value
  if (!keyObj?.key) {
    allowedModels.value = { all: [], chatModels: [], imageModels: [] }
    selectedModel.value = ''
    return
  }

  if (modelsAbortController) modelsAbortController.abort()
  modelsAbortController = new AbortController()
  modelsLoading.value = true
  modelsError.value = ''

  try {
    const result = await fetchAllowedModels(keyObj.key, modelsAbortController.signal)
    allowedModels.value = result
    if (activeMode.value === 'image' && result.imageModels.length === 0) {
      activeMode.value = 'chat'
    }
    if (toolOverride.value === 'image' && result.imageModels.length === 0) {
      toolOverride.value = null
    }
    syncSelectedModelToAllowed()
  } catch (err) {
    if ((err as Error)?.name === 'AbortError') return
    modelsError.value = err instanceof Error ? err.message : '加载模型列表失败'
    allowedModels.value = { all: [], chatModels: [], imageModels: [] }
    selectedModel.value = ''
  } finally {
    modelsLoading.value = false
  }
}

async function quickCreateDefaultKey() {
  if (creatingQuickKey.value) return
  creatingQuickKey.value = true
  quickKeyError.value = ''
  try {
    const groups = await userGroupsAPI.getAvailable()
    const preferred =
      groups.find((g) => g.status === 'active' && g.platform === 'openai' && !g.is_exclusive) ||
      groups.find((g) => g.status === 'active' && g.platform === 'openai') ||
      groups.find((g) => g.status === 'active') ||
      groups[0]

    const created = await keysAPI.create('在线对话默认密钥', preferred ? preferred.id : undefined)
    availableKeys.value = [created, ...availableKeys.value]
    selectedKeyId.value = created.id
    await refreshModels()
  } catch (err) {
    quickKeyError.value =
      err instanceof Error ? err.message : '一键创建失败，请前往「API 密钥」页面手动创建'
  } finally {
    creatingQuickKey.value = false
  }
}

function defaultSessionTitle(mode: ChatMode): string {
  return mode === 'image' ? '新画图任务' : mode === 'ppt' ? '新 PPT 创作' : '新对话'
}

function switchMode(mode: ChatMode) {
  if (mode === 'image' && !hasImageCapability.value) return
  activeMode.value = mode
  toolOverride.value = null
  syncSelectedModelToAllowed()
  if (currentSession.value && currentSession.value.messages.length === 0) {
    currentSession.value.mode = mode
    currentSession.value.model = selectedModel.value
    currentSession.value.title = defaultSessionTitle(mode)
  }
}

function createNewSession(mode: ChatMode = activeMode.value): ChatSession {
  const sess: ChatSession = {
    id: uid('sess'),
    title: defaultSessionTitle(mode),
    mode,
    keyId: selectedKeyId.value,
    model: selectedModel.value,
    systemPrompt: systemPrompt.value,
    messages: [],
    updatedAt: Date.now(),
  }
  sessions.value.unshift(sess)
  currentSessionId.value = sess.id
  activeMode.value = mode
  toolOverride.value = null
  editingUserMsgId.value = null
  syncSelectedModelToAllowed()
  return sess
}

function selectSession(id: string) {
  const sess = sessions.value.find((s) => s.id === id)
  if (!sess) return
  currentSessionId.value = sess.id
  activeMode.value = sess.mode === 'image' && !hasImageCapability.value ? 'chat' : sess.mode
  toolOverride.value = null
  editingUserMsgId.value = null
  if (sess.keyId && availableKeys.value.some((k) => k.id === sess.keyId)) {
    selectedKeyId.value = sess.keyId
  }
  if (sess.model && activeModelOptions.value.includes(sess.model)) {
    selectedModel.value = sess.model
  } else {
    syncSelectedModelToAllowed()
  }
  systemPrompt.value = sess.systemPrompt || ''
  nextTick(() => {
    scrollToBottom(true)
    scheduleMermaidRender(60)
  })
}

async function togglePinSession(sess: ChatSession) {
  sess.pinned = !sess.pinned
  sessions.value = sortSessions(sessions.value)
  await persistSession(sess)
}

function startRenameSession(sess: ChatSession) {
  renamingSessionId.value = sess.id
  renamingTitle.value = sess.title
}

async function commitRenameSession(sess: ChatSession) {
  if (renamingSessionId.value !== sess.id) return
  const nextTitle = renamingTitle.value.trim()
  renamingSessionId.value = null
  if (nextTitle && nextTitle !== sess.title) {
    sess.title = nextTitle.slice(0, 48)
    await persistSession(sess)
  }
}

async function removeSession(id: string) {
  sessions.value = sessions.value.filter((s) => s.id !== id)
  await removeStoredSession(userId.value, id)
  if (currentSessionId.value === id) {
    currentSessionId.value = sessions.value[0]?.id || null
  }
}

function exportCurrentSessionMarkdown() {
  if (!currentSession.value) return
  const md = sessionToMarkdown(currentSession.value)
  const blob = new Blob([md], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const safeName = (currentSession.value.title || 'chat').replace(/[\\/:*?"<>|]/g, '_').slice(0, 40)
  a.href = url
  a.download = `${safeName}.md`
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

function applyPromptPreset(preset: PromptPreset) {
  systemPrompt.value = preset.prompt
}

function saveCurrentAsPreset() {
  const prompt = systemPrompt.value.trim()
  if (!prompt) return
  const title = window.prompt('请给这条提示词预设起个名字：', prompt.slice(0, 12))
  if (!title || !title.trim()) return
  const next: PromptPreset = {
    id: uid('preset'),
    title: title.trim().slice(0, 20),
    prompt,
  }
  customPresets.value = [...customPresets.value, next]
  saveCustomPresets(userId.value, customPresets.value)
}

function removeCustomPreset(id: string) {
  customPresets.value = customPresets.value.filter((p) => p.id !== id)
  saveCustomPresets(userId.value, customPresets.value)
}

function useStarterPrompt(text: string) {
  inputText.value = text
  nextTick(() => {
    autoResizeTextarea()
    textareaRef.value?.focus()
  })
}

function handleInChatPptClick() {
  if (currentMessages.value.length > 0 && !inputText.value.trim()) {
    toolOverride.value = 'ppt'
    void handleSubmit('请将以上完整讨论内容提炼制作成一份结构清晰、重点突出的专业演示 PPT')
    return
  }
  toolOverride.value = 'ppt'
  nextTick(() => textareaRef.value?.focus())
}

async function processIncomingFiles(files: File[]) {
  const slice = files.slice(0, 5)
  fileParseError.value = ''
  for (const f of slice) {
    parsingFileText.value = `正在本地解析 ${f.name}…`
    try {
      const att = await parseAttachmentFile(f, uid)
      pendingAttachments.value.push(att)
    } catch (err) {
      fileParseError.value = err instanceof Error ? err.message : `解析 ${f.name} 失败`
    }
  }
  parsingFileText.value = ''
}

async function handleFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (files.length) await processIncomingFiles(files)
}

function handleDragEnter(e: DragEvent) {
  if (!e.dataTransfer?.types?.includes('Files')) return
  dragDepth++
  isDraggingFiles.value = true
}

function handleDragOver(e: DragEvent) {
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy'
}

function handleDragLeave() {
  dragDepth = Math.max(0, dragDepth - 1)
  if (dragDepth === 0) isDraggingFiles.value = false
}

async function handleDrop(e: DragEvent) {
  dragDepth = 0
  isDraggingFiles.value = false
  const files = Array.from(e.dataTransfer?.files || [])
  if (files.length) await processIncomingFiles(files)
}

async function handlePaste(e: ClipboardEvent) {
  const items = Array.from(e.clipboardData?.items || [])
  const pastedFiles: File[] = []
  for (const item of items) {
    if (item.kind === 'file') {
      const f = item.getAsFile()
      if (f) pastedFiles.push(f)
    }
  }
  if (pastedFiles.length) {
    await processIncomingFiles(pastedFiles)
  }
}

function removeAttachment(id: string) {
  pendingAttachments.value = pendingAttachments.value.filter((a) => a.id !== id)
}

function useImageAsReference(img: GeneratedImageItem) {
  pendingAttachments.value.push({
    id: uid('ref'),
    name: `generated-${Date.now().toString().slice(-4)}.png`,
    mimeType: 'image/png',
    dataUrl: img.dataUrl,
    kind: 'image',
  })
  if (activeMode.value === 'chat') {
    toolOverride.value = 'image'
  } else if (activeMode.value !== 'image' && hasImageCapability.value) {
    switchMode('image')
  }
  nextTick(() => textareaRef.value?.focus())
}

function handleComposerKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    if (canSubmit.value) {
      void handleSubmit()
    }
  }
}

function stopGeneration() {
  if (activeAbortController) {
    activeAbortController.abort()
    activeAbortController = null
  }
  isGenerating.value = false
  activeAssistantMsgId.value = null
  liveStatusText.value = ''
  if (currentSession.value) {
    void saveSession(userId.value, currentSession.value)
  }
}

async function persistSession(sess: ChatSession) {
  sess.updatedAt = Date.now()
  sessions.value = sortSessions(sessions.value)
  await saveSession(userId.value, sess)
}

async function executeAssistantTurn(opts: {
  sess: ChatSession
  actionMode: ChatMode
  userMsg: ChatMessage
  historyUpToUser: ChatMessage[]
  previousDeckForEdit?: PptDeck | null
  conversationContextForPpt?: string
}) {
  const keyObj = selectedKey.value
  if (!keyObj?.key) return

  const model =
    opts.actionMode === 'image'
      ? activeMode.value === 'image' && selectedModel.value
        ? selectedModel.value
        : allowedModels.value.imageModels[0] || ''
      : selectedModel.value || allowedModels.value.chatModels[0] || ''

  if (!model) return

  const assistantMsg: ChatMessage = {
    id: uid('asst'),
    role: 'assistant',
    content: '',
    model,
    createdAt: Date.now(),
  }
  opts.sess.messages.push(assistantMsg)
  activeAssistantMsgId.value = assistantMsg.id
  isGenerating.value = true
  liveStatusText.value = ''
  isUserNearBottom.value = true
  scrollToBottom(true)

  activeAbortController = new AbortController()
  const startedAt = Date.now()
  let statusTicker: ReturnType<typeof setInterval> | null = null

  try {
    if (opts.actionMode === 'chat') {
      let reasoningStart: number | null = null
      let reasoningDone = false
      const res = await streamChatCompletion({
        apiKey: keyObj.key,
        model,
        messages: opts.historyUpToUser,
        systemPrompt: systemPrompt.value,
        reasoningEffort: reasoningEffort.value,
        signal: activeAbortController.signal,
        onDelta: ({ content, reasoning, usage }) => {
          if (reasoning) {
            if (reasoningStart === null) reasoningStart = Date.now()
            assistantMsg.reasoning = (assistantMsg.reasoning || '') + reasoning
          }
          if (content) {
            if (reasoningStart !== null && !reasoningDone) {
              assistantMsg.reasoningMs = Date.now() - reasoningStart
              reasoningDone = true
            }
            assistantMsg.content += content
          }
          if (usage) {
            assistantMsg.usage = usage
          }
          scrollToBottom(false)
        },
      })
      if (reasoningStart !== null && !reasoningDone) {
        assistantMsg.reasoningMs = Date.now() - reasoningStart
      }
      assistantMsg.ttftMs = res.ttftMs
      assistantMsg.elapsedMs = res.elapsedMs
      if (res.usage) assistantMsg.usage = res.usage
    } else if (opts.actionMode === 'image') {
      const refImgs = (opts.userMsg.attachments || []).filter((a) => isImageAttachment(a))
      const actionLabel = refImgs.length > 0 ? '正在改图' : '正在生成图片'
      liveStatusText.value = `${actionLabel}（${model} · 0s）…`
      statusTicker = setInterval(() => {
        const sec = Math.floor((Date.now() - startedAt) / 1000)
        liveStatusText.value = `${actionLabel}（${model} · ${sec}s）…`
      }, 1000)
      const images = await generateOrEditImage({
        apiKey: keyObj.key,
        model,
        prompt: opts.userMsg.content || 'Refine and enhance this image',
        size: imageSize.value,
        quality: imageQuality.value,
        referenceImages: refImgs,
        signal: activeAbortController.signal,
      })
      assistantMsg.generatedImages = images
      assistantMsg.elapsedMs = Date.now() - startedAt
      if (images[0]?.revisedPrompt) {
        assistantMsg.content = `> 优化提示词：${images[0].revisedPrompt}`
      }
    } else if (opts.actionMode === 'ppt') {
      const deck = await generatePptDeck({
        apiKey: keyObj.key,
        model,
        topic: opts.userMsg.content || '请根据我上传的资料制作一份精炼专业的演示 PPT',
        theme: pptTheme.value,
        previousDeck: opts.previousDeckForEdit ?? null,
        conversationContext: opts.conversationContextForPpt,
        attachments: opts.userMsg.attachments,
        autoIllustrate: pptAutoIllustrate.value && hasImageCapability.value,
        imageModel: allowedModels.value.imageModels[0],
        signal: activeAbortController.signal,
        onStatus: (s) => {
          liveStatusText.value = s
        },
      })
      assistantMsg.pptDeck = deck
      assistantMsg.elapsedMs = Date.now() - startedAt
      assistantMsg.content = opts.previousDeckForEdit
        ? `已根据你的新要求更新《**${deck.title}**》（共 **${deck.slides.length}** 页），你可以点击「编辑文字 / 重写本页」继续微调，或直接导出 \`.pptx\`。`
        : `已为你生成《**${deck.title}**》（共 **${deck.slides.length}** 页），支持点击「编辑文字 / 重写本页 / 本页配图」精修，或直接导出可编辑 \`.pptx\`。`
    }
  } catch (err) {
    if ((err as Error)?.name !== 'AbortError') {
      assistantMsg.error = err instanceof Error ? err.message : '请求失败，请重试'
    }
  } finally {
    if (statusTicker) clearInterval(statusTicker)
    isGenerating.value = false
    activeAssistantMsgId.value = null
    liveStatusText.value = ''
    activeAbortController = null
    await persistSession(opts.sess)
    scrollToBottom(false)
    scheduleMermaidRender(80)
  }
}

async function handleSubmit(forcedPrompt?: string) {
  if (isGenerating.value || !selectedKey.value) return
  const text = (forcedPrompt ?? inputText.value).trim()
  const attachments = [...pendingAttachments.value]
  if (!text && attachments.length === 0) return

  const actionMode = effectiveActionMode.value
  let sess = currentSession.value
  if (!sess) {
    sess = createNewSession(activeMode.value)
  }

  const prevMessagesBeforeThis = [...sess.messages]
  const previousDeck = actionMode === 'ppt' ? latestPptDeck.value : null
  const conversationContextForPpt =
    actionMode === 'ppt' && activeMode.value === 'chat' && prevMessagesBeforeThis.length > 0
      ? buildConversationTranscript(prevMessagesBeforeThis)
      : undefined

  const userMsg: ChatMessage = {
    id: uid('user'),
    role: 'user',
    content:
      text ||
      (attachments.some((a) => isImageAttachment(a)) ? '请分析这张图片' : '请结合我上传的文档进行分析'),
    attachments: attachments.length > 0 ? attachments : undefined,
    createdAt: Date.now(),
  }

  if (sess.messages.length === 0) {
    sess.title = userMsg.content.slice(0, 26)
  }
  sess.keyId = selectedKey.value.id
  sess.model = selectedModel.value
  sess.systemPrompt = systemPrompt.value
  sess.messages.push(userMsg)

  inputText.value = ''
  pendingAttachments.value = []
  toolOverride.value = null
  nextTick(autoResizeTextarea)

  await executeAssistantTurn({
    sess,
    actionMode,
    userMsg,
    historyUpToUser: [...sess.messages],
    previousDeckForEdit: previousDeck,
    conversationContextForPpt,
  })
}

async function regenerateAssistantMessage(assistantIdx: number) {
  const sess = currentSession.value
  if (!sess || isGenerating.value || !selectedKey.value) return
  const target = sess.messages[assistantIdx]
  if (!target || target.role !== 'assistant') return

  let userIdx = assistantIdx - 1
  while (userIdx >= 0 && sess.messages[userIdx].role !== 'user') userIdx--
  if (userIdx < 0) return
  const userMsg = sess.messages[userIdx]

  const actionMode: ChatMode = target.generatedImages?.length
    ? 'image'
    : target.pptDeck
      ? 'ppt'
      : sess.mode

  let previousDeck: PptDeck | null = null
  for (let i = userIdx - 1; i >= 0; i--) {
    if (sess.messages[i].pptDeck) {
      previousDeck = sess.messages[i].pptDeck!
      break
    }
  }
  const conversationContextForPpt =
    actionMode === 'ppt' && sess.mode === 'chat' && userIdx > 0
      ? buildConversationTranscript(sess.messages.slice(0, userIdx))
      : undefined

  sess.messages = sess.messages.slice(0, assistantIdx)

  await executeAssistantTurn({
    sess,
    actionMode,
    userMsg,
    historyUpToUser: [...sess.messages],
    previousDeckForEdit: previousDeck,
    conversationContextForPpt,
  })
}

function startEditUserMessage(msg: ChatMessage) {
  editingUserMsgId.value = msg.id
  editingUserMsgText.value = msg.content
}

async function commitEditUserMessage(userIdx: number) {
  const sess = currentSession.value
  if (!sess || isGenerating.value || !selectedKey.value) return
  const nextText = editingUserMsgText.value.trim()
  if (!nextText) return
  const userMsg = sess.messages[userIdx]
  if (!userMsg || userMsg.role !== 'user') return

  userMsg.content = nextText
  editingUserMsgId.value = null
  sess.messages = sess.messages.slice(0, userIdx + 1)

  const actionMode = sess.mode
  let previousDeck: PptDeck | null = null
  for (let i = userIdx - 1; i >= 0; i--) {
    if (sess.messages[i].pptDeck) {
      previousDeck = sess.messages[i].pptDeck!
      break
    }
  }

  await executeAssistantTurn({
    sess,
    actionMode,
    userMsg,
    historyUpToUser: [...sess.messages],
    previousDeckForEdit: previousDeck,
  })
}

async function handleDeckUpdate(msg: ChatMessage, updatedDeck: PptDeck) {
  msg.pptDeck = updatedDeck
  if (currentSession.value) {
    await persistSession(currentSession.value)
  }
}

async function handleRegeneratePptSlide(msg: ChatMessage, payload: { slideIndex: number; instruction: string }) {
  const keyObj = selectedKey.value
  const chatModel = selectedModel.value || allowedModels.value.chatModels[0]
  if (!keyObj?.key || !chatModel || !msg.pptDeck || pptBusyMsgId.value) return

  pptBusyMsgId.value = msg.id
  pptBusySlideIndex.value = payload.slideIndex
  pptBusyAction.value = 'regen'
  try {
    const newSlide = await regenerateSinglePptSlide({
      apiKey: keyObj.key,
      model: chatModel,
      deck: msg.pptDeck,
      slideIndex: payload.slideIndex,
      instruction: payload.instruction,
    })
    const cloned = JSON.parse(JSON.stringify(msg.pptDeck)) as PptDeck
    cloned.slides[payload.slideIndex] = newSlide
    if (payload.slideIndex === 0 && newSlide.title) cloned.title = newSlide.title
    msg.pptDeck = cloned
    if (currentSession.value) await persistSession(currentSession.value)
  } catch (err) {
    msg.error = err instanceof Error ? err.message : '重写本页失败'
  } finally {
    pptBusyMsgId.value = null
    pptBusySlideIndex.value = null
    pptBusyAction.value = null
  }
}

async function handleIllustratePptSlide(msg: ChatMessage, payload: { slideIndex: number }) {
  const keyObj = selectedKey.value
  const imageModel = allowedModels.value.imageModels[0]
  if (!keyObj?.key || !imageModel || !msg.pptDeck || pptBusyMsgId.value) return
  const slide = msg.pptDeck.slides[payload.slideIndex]
  if (!slide) return

  pptBusyMsgId.value = msg.id
  pptBusySlideIndex.value = payload.slideIndex
  pptBusyAction.value = 'illustrate'
  try {
    const dataUrl = await illustrateSinglePptSlide({
      apiKey: keyObj.key,
      imageModel,
      deckTitle: msg.pptDeck.title,
      slide,
    })
    const cloned = JSON.parse(JSON.stringify(msg.pptDeck)) as PptDeck
    cloned.slides[payload.slideIndex].imageDataUrl = dataUrl
    msg.pptDeck = cloned
    if (currentSession.value) await persistSession(currentSession.value)
  } catch (err) {
    msg.error = err instanceof Error ? err.message : '本页配图失败'
  } finally {
    pptBusyMsgId.value = null
    pptBusySlideIndex.value = null
    pptBusyAction.value = null
  }
}

async function copyText(text: string, id: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedMsgId.value = id
    setTimeout(() => {
      if (copiedMsgId.value === id) copiedMsgId.value = null
    }, 1500)
  } catch {
    // ignore clipboard errors
  }
}

function handleMessageAreaClick(e: MouseEvent) {
  const el = e.target as HTMLElement | null
  if (!el) return

  const previewBtn = el.closest<HTMLButtonElement>('[data-preview-code]')
  if (previewBtn) {
    const encoded = previewBtn.getAttribute('data-preview-code') || ''
    const lang = previewBtn.getAttribute('data-preview-lang') || 'html'
    if (encoded) {
      previewModal.lang = lang
      previewModal.code = decodeURIComponent(encoded)
      previewModal.open = true
    }
    return
  }

  const copyBtn = el.closest<HTMLButtonElement>('[data-copy-code]')
  if (copyBtn) {
    const encoded = copyBtn.getAttribute('data-copy-code')
    if (!encoded) return
    const code = decodeURIComponent(encoded)
    navigator.clipboard.writeText(code).then(() => {
      const prev = copyBtn.textContent
      copyBtn.textContent = '已复制'
      setTimeout(() => {
        copyBtn.textContent = prev || '复制代码'
      }, 1400)
    }).catch(() => {})
  }
}

function downloadImage(dataUrl: string, idx: number) {
  const a = document.createElement('a')
  a.href = dataUrl
  a.download = `hookai-image-${Date.now()}-${idx + 1}.png`
  a.click()
}

async function initWorkspace() {
  keysLoading.value = true
  try {
    const [keyRes, storedSessions] = await Promise.all([
      keysAPI.list(1, 100, { status: 'active' }),
      loadSessions(userId.value),
    ])

    customPresets.value = loadCustomPresets(userId.value)

    const items = (keyRes.items || []).filter((k) => {
      if (k.status !== 'active') return false
      const platform = k.group?.platform
      return !platform || platform === 'openai' || platform === 'composite'
    })
    availableKeys.value = items
    sessions.value = storedSessions

    const queryKeyId = Number(route.query.key_id || 0)
    if (queryKeyId && items.some((k) => k.id === queryKeyId)) {
      selectedKeyId.value = queryKeyId
    } else if (items.length > 0) {
      selectedKeyId.value = items[0].id
    }

    const queryMode = String(route.query.mode || '')
    if (queryMode === 'image' || queryMode === 'ppt' || queryMode === 'chat') {
      activeMode.value = queryMode
    }

    if (selectedKeyId.value) {
      await refreshModels()
    }

    if (storedSessions.length > 0 && !queryKeyId) {
      selectSession(storedSessions[0].id)
    } else {
      createNewSession(activeMode.value)
    }
  } finally {
    keysLoading.value = false
  }
}

watch(selectedKeyId, (newVal, oldVal) => {
  if (newVal && newVal !== oldVal && !keysLoading.value) {
    void refreshModels()
  }
})

watch(
  () => currentMessages.value.length,
  () => {
    scheduleMermaidRender(150)
  }
)

onMounted(() => {
  void initWorkspace()
})

onBeforeUnmount(() => {
  if (activeAbortController) activeAbortController.abort()
  if (modelsAbortController) modelsAbortController.abort()
  if (scrollRafId !== null) cancelAnimationFrame(scrollRafId)
  if (mermaidTimer) clearTimeout(mermaidTimer)
})
</script>

<style scoped>
.bg-checkered {
  background-image:
    linear-gradient(45deg, rgba(148, 163, 184, 0.14) 25%, transparent 25%),
    linear-gradient(-45deg, rgba(148, 163, 184, 0.14) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgba(148, 163, 184, 0.14) 75%),
    linear-gradient(-45deg, transparent 75%, rgba(148, 163, 184, 0.14) 75%);
  background-size: 16px 16px;
  background-position: 0 0, 0 8px, 8px -8px, -8px 0;
}

.chat-markdown :deep(p) {
  margin-top: 0.45rem;
  margin-bottom: 0.45rem;
  line-height: 1.72;
}

.chat-markdown :deep(p:first-child) {
  margin-top: 0;
}

.chat-markdown :deep(p:last-child) {
  margin-bottom: 0;
}

.chat-markdown :deep(ul),
.chat-markdown :deep(ol) {
  margin: 0.45rem 0;
  padding-left: 1.35rem;
}

.chat-markdown :deep(li) {
  margin: 0.2rem 0;
}

.chat-markdown :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 0.75rem 0;
  font-size: 0.82rem;
}

.chat-markdown :deep(th),
.chat-markdown :deep(td) {
  border: 1px solid rgba(148, 163, 184, 0.3);
  padding: 0.4rem 0.65rem;
  text-align: left;
}

.chat-markdown :deep(th) {
  background-color: rgba(148, 163, 184, 0.12);
  font-weight: 600;
}

.chat-markdown :deep(code:not(pre code)) {
  border-radius: 0.35rem;
  background-color: rgba(148, 163, 184, 0.16);
  padding: 0.12rem 0.35rem;
  font-size: 0.84em;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.chat-markdown :deep(blockquote) {
  border-left: 3px solid rgb(59 130 246 / 0.6);
  padding-left: 0.85rem;
  margin: 0.6rem 0;
  opacity: 0.85;
}

.chat-markdown :deep(.hljs) {
  color: #e6edf3;
  background: transparent;
}
.chat-markdown :deep(.hljs-comment),
.chat-markdown :deep(.hljs-quote) {
  color: #8b949e;
  font-style: italic;
}
.chat-markdown :deep(.hljs-keyword),
.chat-markdown :deep(.hljs-selector-tag),
.chat-markdown :deep(.hljs-subst),
.chat-markdown :deep(.hljs-template-tag) {
  color: #ff7b72;
}
.chat-markdown :deep(.hljs-string),
.chat-markdown :deep(.hljs-doctag),
.chat-markdown :deep(.hljs-regexp),
.chat-markdown :deep(.hljs-attr) {
  color: #a5d6ff;
}
.chat-markdown :deep(.hljs-title),
.chat-markdown :deep(.hljs-section),
.chat-markdown :deep(.hljs-function),
.chat-markdown :deep(.hljs-title.function_) {
  color: #d2a8ff;
}
.chat-markdown :deep(.hljs-number),
.chat-markdown :deep(.hljs-literal),
.chat-markdown :deep(.hljs-variable),
.chat-markdown :deep(.hljs-template-variable),
.chat-markdown :deep(.hljs-tag .hljs-attr) {
  color: #79c0ff;
}
.chat-markdown :deep(.hljs-type),
.chat-markdown :deep(.hljs-built_in),
.chat-markdown :deep(.hljs-class .hljs-title),
.chat-markdown :deep(.hljs-title.class_) {
  color: #ffa657;
}
.chat-markdown :deep(.hljs-name),
.chat-markdown :deep(.hljs-tag),
.chat-markdown :deep(.hljs-selector-id),
.chat-markdown :deep(.hljs-selector-class) {
  color: #7ee787;
}
.chat-markdown :deep(.hljs-addition) {
  color: #aff5b4;
  background-color: rgba(46, 160, 67, 0.2);
}
.chat-markdown :deep(.hljs-deletion) {
  color: #ffdcd7;
  background-color: rgba(248, 81, 73, 0.2);
}

.chat-markdown :deep(.katex-display) {
  margin: 0.5rem 0;
  overflow-x: auto;
  overflow-y: hidden;
}
</style>
