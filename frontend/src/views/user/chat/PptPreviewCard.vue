<template>
  <div class="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-700 dark:bg-dark-900">
    <!-- Header bar -->
    <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 bg-gray-50/80 px-4 py-2.5 dark:border-dark-800 dark:bg-dark-800/60">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-2">
          <span class="inline-flex items-center rounded-md bg-primary-100 px-2 py-0.5 text-[11px] font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
            PPT · {{ deck.slides.length }} 页
          </span>
          <h3 class="truncate text-sm font-semibold text-gray-900 dark:text-white">{{ deck.title }}</h3>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <!-- Theme dots -->
        <div class="flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-1.5 py-1 dark:border-dark-700 dark:bg-dark-900">
          <button
            v-for="th in themeList"
            :key="th.id"
            type="button"
            @click="selectTheme(th.id)"
            :title="th.nameZh"
            class="h-4 w-4 rounded-full border-2 transition-transform"
            :class="activeTheme === th.id ? 'scale-110 border-gray-900 dark:border-white' : 'border-transparent opacity-70 hover:opacity-100'"
            :style="{ backgroundColor: th.accent }"
          />
        </div>

        <button
          type="button"
          @click="editMode = !editMode"
          class="rounded-lg border px-2.5 py-1 text-xs font-medium transition"
          :class="
            editMode
              ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
              : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700'
          "
        >
          {{ editMode ? '完成编辑' : '编辑文字' }}
        </button>

        <button
          v-if="canEditWithAi"
          type="button"
          :disabled="busySlideIndex !== null"
          @click="showRegenBar = !showRegenBar"
          class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 disabled:opacity-50 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700"
        >
          {{ busySlideIndex === activeIndex && busyAction === 'regen' ? '重写中…' : '重写本页' }}
        </button>

        <button
          v-if="canIllustrate"
          type="button"
          :disabled="busySlideIndex !== null"
          @click="$emit('illustrate-slide', { slideIndex: activeIndex })"
          class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 disabled:opacity-50 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700"
        >
          {{ busySlideIndex === activeIndex && busyAction === 'illustrate' ? '配图中…' : currentSlide?.imageDataUrl ? '重配本页图' : '本页配图' }}
        </button>

        <button
          type="button"
          @click="showNotes = !showNotes"
          class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700"
        >
          {{ showNotes ? '隐藏备注' : '演讲备注' }}
        </button>

        <button
          type="button"
          @click="fullscreen = true"
          class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700"
        >
          全屏演示
        </button>

        <button
          type="button"
          :disabled="exporting"
          @click="handleExport"
          class="inline-flex items-center gap-1.5 rounded-lg bg-primary-600 px-3 py-1 text-xs font-medium text-white shadow-sm transition hover:bg-primary-700 disabled:opacity-50"
        >
          <Icon name="download" size="xs" />
          <span>{{ exporting ? '正在导出…' : '导出 .pptx' }}</span>
        </button>
      </div>
    </div>

    <!-- Single-slide AI Rewrite prompt bar -->
    <div
      v-if="showRegenBar && canEditWithAi"
      class="flex flex-wrap items-center gap-2 border-b border-primary-100 bg-primary-50/50 px-4 py-2 dark:border-primary-900/30 dark:bg-primary-950/20"
    >
      <input
        v-model="regenInstruction"
        type="text"
        @keydown.enter.prevent="submitRegenSlide"
        :placeholder="`告诉 AI 如何优化第 ${activeIndex + 1} 页（如：精简要点 / 改成数据指标页 / 补充案例；留空自动优化）`"
        class="min-w-[220px] flex-1 rounded-lg border border-gray-200 bg-white px-3 py-1.5 text-xs text-gray-800 focus:border-primary-500 focus:outline-none dark:border-dark-700 dark:bg-dark-900 dark:text-dark-100"
      />
      <button
        type="button"
        :disabled="busySlideIndex !== null"
        @click="submitRegenSlide"
        class="rounded-lg bg-primary-600 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-primary-700 disabled:opacity-50"
      >
        确认重写本页
      </button>
      <button
        type="button"
        @click="showRegenBar = false"
        class="rounded-lg px-2 py-1.5 text-xs text-gray-500 hover:text-gray-700 dark:text-dark-400"
      >
        取消
      </button>
    </div>

    <!-- 16:9 Active Slide Stage -->
    <div class="bg-gray-100/70 p-3 sm:p-4 dark:bg-dark-950/60">
      <div
        v-if="currentSlide"
        class="relative mx-auto aspect-video w-full max-w-3xl overflow-hidden rounded-xl border shadow-md transition-colors"
        :style="stageStyle"
      >
        <!-- Busy overlay on single-slide AI update -->
        <div
          v-if="busySlideIndex === activeIndex"
          class="absolute inset-0 z-10 flex items-center justify-center bg-black/45 backdrop-blur-[2px]"
        >
          <div class="flex items-center gap-2 rounded-full bg-white/95 px-4 py-2 text-xs font-medium text-gray-800 shadow-lg dark:bg-dark-900 dark:text-dark-100">
            <span class="h-2 w-2 animate-pulse rounded-full bg-primary-500" />
            <span>{{ busyAction === 'illustrate' ? '正在为本页生成 AI 配图…' : '正在重写本页内容…' }}</span>
          </div>
        </div>

        <!-- Top accent stripe on content slides -->
        <div
          v-if="currentSlide.layout !== 'cover' && currentSlide.layout !== 'closing'"
          class="h-1.5 w-full"
          :style="{ backgroundColor: theme.accent }"
        />

        <!-- Cover Layout -->
        <div
          v-if="currentSlide.layout === 'cover'"
          class="flex h-full items-center gap-6 px-8 py-6 sm:px-12"
        >
          <div class="h-3/5 w-1.5 shrink-0 rounded-full" :style="{ backgroundColor: theme.accent }" />
          <div class="min-w-0 flex-1 space-y-3">
            <div class="text-xs font-semibold uppercase tracking-widest" :style="{ color: theme.accent }">
              PRESENTATION
            </div>
            <h2 class="text-xl font-bold leading-snug sm:text-3xl" :style="{ color: theme.coverText }">
              {{ currentSlide.title }}
            </h2>
            <p v-if="currentSlide.subtitle || deck.subtitle" class="text-xs leading-relaxed sm:text-base" :style="{ color: theme.coverMuted }">
              {{ currentSlide.subtitle || deck.subtitle }}
            </p>
          </div>
          <img
            v-if="currentSlide.imageDataUrl"
            :src="currentSlide.imageDataUrl"
            alt="cover visual"
            class="hidden h-4/5 w-2/5 shrink-0 rounded-xl object-cover shadow-lg sm:block"
          />
        </div>

        <!-- Closing Layout -->
        <div
          v-else-if="currentSlide.layout === 'closing'"
          class="flex h-full flex-col items-center justify-center px-10 text-center"
        >
          <div class="mb-4 h-1 w-16 rounded-full" :style="{ backgroundColor: theme.accent }" />
          <h2 class="text-2xl font-bold sm:text-4xl" :style="{ color: theme.coverText }">
            {{ currentSlide.title }}
          </h2>
          <p v-if="currentSlide.subtitle" class="mt-3 max-w-xl text-xs sm:text-base" :style="{ color: theme.coverMuted }">
            {{ currentSlide.subtitle }}
          </p>
        </div>

        <!-- Content Layouts -->
        <div v-else class="flex h-[calc(100%-6px)] flex-col px-6 py-4 sm:px-9 sm:py-5">
          <div class="mb-3 shrink-0">
            <h3 class="text-base font-bold sm:text-xl" :style="{ color: theme.text }">
              {{ currentSlide.title }}
            </h3>
            <p v-if="currentSlide.subtitle" class="mt-0.5 text-[11px] sm:text-xs" :style="{ color: theme.muted }">
              {{ currentSlide.subtitle }}
            </p>
          </div>

          <!-- Two-column -->
          <div v-if="currentSlide.layout === 'two-column'" class="grid min-h-0 flex-1 grid-cols-2 gap-3 sm:gap-4">
            <div
              class="overflow-y-auto rounded-xl border p-3 sm:p-4"
              :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
            >
              <div class="mb-2 text-xs font-bold sm:text-sm" :style="{ color: theme.accent }">
                {{ currentSlide.leftTitle || '要点一' }}
              </div>
              <ul class="space-y-1.5 text-[11px] leading-relaxed sm:text-xs" :style="{ color: theme.text }">
                <li v-for="(b, bi) in currentSlide.leftBullets || []" :key="bi" class="flex gap-1.5">
                  <span class="mt-1 h-1.5 w-1.5 shrink-0 rounded-full" :style="{ backgroundColor: theme.accent }" />
                  <span>{{ b }}</span>
                </li>
              </ul>
            </div>
            <div
              class="overflow-y-auto rounded-xl border p-3 sm:p-4"
              :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
            >
              <div class="mb-2 text-xs font-bold sm:text-sm" :style="{ color: theme.accent }">
                {{ currentSlide.rightTitle || '要点二' }}
              </div>
              <ul class="space-y-1.5 text-[11px] leading-relaxed sm:text-xs" :style="{ color: theme.text }">
                <li v-for="(b, bi) in currentSlide.rightBullets || []" :key="bi" class="flex gap-1.5">
                  <span class="mt-1 h-1.5 w-1.5 shrink-0 rounded-full" :style="{ backgroundColor: theme.accent }" />
                  <span>{{ b }}</span>
                </li>
              </ul>
            </div>
          </div>

          <!-- Metrics -->
          <div v-else-if="currentSlide.layout === 'metrics' && currentSlide.metrics?.length" class="flex min-h-0 flex-1 flex-col gap-3">
            <div
              class="grid flex-1 gap-2.5 sm:gap-3"
              :style="{ gridTemplateColumns: `repeat(${Math.min(currentSlide.metrics.length, 4)}, minmax(0, 1fr))` }"
            >
              <div
                v-for="(m, mi) in currentSlide.metrics"
                :key="mi"
                class="flex flex-col justify-center rounded-xl border p-3 sm:p-4"
                :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
              >
                <div class="text-lg font-extrabold sm:text-2xl" :style="{ color: theme.accent }">{{ m.value }}</div>
                <div class="mt-1 text-xs font-semibold sm:text-sm" :style="{ color: theme.text }">{{ m.label }}</div>
                <div v-if="m.desc" class="mt-1 text-[10px] leading-snug sm:text-xs" :style="{ color: theme.muted }">{{ m.desc }}</div>
              </div>
            </div>
            <ul v-if="currentSlide.bullets?.length" class="space-y-1 text-[11px] sm:text-xs" :style="{ color: theme.text }">
              <li v-for="(b, bi) in currentSlide.bullets" :key="bi" class="truncate">• {{ b }}</li>
            </ul>
          </div>

          <!-- Agenda -->
          <div v-else-if="currentSlide.layout === 'agenda'" class="grid min-h-0 flex-1 grid-cols-2 content-start gap-2.5 sm:gap-3">
            <div
              v-for="(b, bi) in currentSlide.bullets || []"
              :key="bi"
              class="flex items-center gap-3 rounded-xl border px-3 py-2.5 sm:px-4 sm:py-3"
              :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
            >
              <span class="text-base font-extrabold sm:text-lg" :style="{ color: theme.accent }">
                {{ String(bi + 1).padStart(2, '0') }}
              </span>
              <span class="text-xs font-medium leading-snug sm:text-sm" :style="{ color: theme.text }">{{ b }}</span>
            </div>
          </div>

          <!-- Bullets (optional right AI image) -->
          <div v-else class="flex min-h-0 flex-1 gap-4">
            <div
              class="min-w-0 flex-1 overflow-y-auto rounded-xl border p-3.5 sm:p-5"
              :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
            >
              <ul class="space-y-2 text-xs leading-relaxed sm:text-sm" :style="{ color: theme.text }">
                <li v-for="(b, bi) in currentSlide.bullets || []" :key="bi" class="flex gap-2">
                  <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full" :style="{ backgroundColor: theme.accent }" />
                  <span>{{ b }}</span>
                </li>
              </ul>
            </div>
            <img
              v-if="currentSlide.imageDataUrl"
              :src="currentSlide.imageDataUrl"
              alt="slide visual"
              class="hidden h-full w-2/5 shrink-0 rounded-xl object-cover shadow sm:block"
            />
          </div>

          <!-- Slide footer -->
          <div class="mt-2 flex items-center justify-between text-[10px]" :style="{ color: theme.muted }">
            <span class="truncate">{{ deck.title }}</span>
            <span>{{ activeIndex + 1 }} / {{ deck.slides.length }}</span>
          </div>
        </div>
      </div>

      <!-- Inline Slide Editor Panel (Real-time live editing) -->
      <div
        v-if="editMode && currentSlide"
        class="mx-auto mt-3 max-w-3xl space-y-3 rounded-xl border border-primary-200 bg-white p-3.5 text-xs shadow-sm dark:border-primary-900/40 dark:bg-dark-900"
      >
        <div class="flex items-center justify-between">
          <span class="font-semibold text-gray-800 dark:text-dark-100">直接修改第 {{ activeIndex + 1 }} 页内容（实时保存并同步导出）</span>
          <button
            v-if="currentSlide.imageDataUrl"
            type="button"
            @click="updateCurrentSlide({ imageDataUrl: undefined })"
            class="text-[11px] text-red-500 hover:underline"
          >
            移除本页配图
          </button>
        </div>

        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-[11px] text-gray-500 dark:text-dark-400">页面标题</label>
            <input
              :value="currentSlide.title"
              @input="updateCurrentSlide({ title: ($event.target as HTMLInputElement).value })"
              type="text"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
          </div>
          <div>
            <label class="mb-1 block text-[11px] text-gray-500 dark:text-dark-400">副标题 / 结论</label>
            <input
              :value="currentSlide.subtitle || ''"
              @input="updateCurrentSlide({ subtitle: ($event.target as HTMLInputElement).value })"
              type="text"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
          </div>
        </div>

        <!-- Bullets editor -->
        <div v-if="currentSlide.layout === 'bullets' || currentSlide.layout === 'agenda' || currentSlide.layout === 'metrics'">
          <div class="mb-1 flex items-center justify-between">
            <label class="text-[11px] text-gray-500 dark:text-dark-400">页面要点</label>
            <button
              type="button"
              @click="addBullet('bullets')"
              class="text-[11px] font-medium text-primary-600 hover:underline dark:text-primary-400"
            >
              + 添加要点
            </button>
          </div>
          <div class="space-y-1.5">
            <div v-for="(b, bi) in currentSlide.bullets || []" :key="bi" class="flex items-center gap-1.5">
              <input
                :value="b"
                @input="updateBullet('bullets', bi, ($event.target as HTMLInputElement).value)"
                type="text"
                class="flex-1 rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
              <button
                type="button"
                @click="removeBullet('bullets', bi)"
                class="rounded px-1.5 py-1 text-gray-400 hover:bg-red-50 hover:text-red-500 dark:hover:bg-red-950/30"
              >
                ×
              </button>
            </div>
          </div>
        </div>

        <!-- Two-column editor -->
        <div v-if="currentSlide.layout === 'two-column'" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="space-y-1.5">
            <input
              :value="currentSlide.leftTitle || ''"
              @input="updateCurrentSlide({ leftTitle: ($event.target as HTMLInputElement).value })"
              placeholder="左栏标题"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs font-medium text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
            <div v-for="(b, bi) in currentSlide.leftBullets || []" :key="bi" class="flex items-center gap-1">
              <input
                :value="b"
                @input="updateBullet('leftBullets', bi, ($event.target as HTMLInputElement).value)"
                class="flex-1 rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
              <button type="button" @click="removeBullet('leftBullets', bi)" class="px-1 text-gray-400 hover:text-red-500">×</button>
            </div>
            <button type="button" @click="addBullet('leftBullets')" class="text-[11px] text-primary-600 hover:underline">+ 左栏要点</button>
          </div>
          <div class="space-y-1.5">
            <input
              :value="currentSlide.rightTitle || ''"
              @input="updateCurrentSlide({ rightTitle: ($event.target as HTMLInputElement).value })"
              placeholder="右栏标题"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs font-medium text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
            <div v-for="(b, bi) in currentSlide.rightBullets || []" :key="bi" class="flex items-center gap-1">
              <input
                :value="b"
                @input="updateBullet('rightBullets', bi, ($event.target as HTMLInputElement).value)"
                class="flex-1 rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
              <button type="button" @click="removeBullet('rightBullets', bi)" class="px-1 text-gray-400 hover:text-red-500">×</button>
            </div>
            <button type="button" @click="addBullet('rightBullets')" class="text-[11px] text-primary-600 hover:underline">+ 右栏要点</button>
          </div>
        </div>

        <!-- Metrics editor -->
        <div v-if="currentSlide.layout === 'metrics' && currentSlide.metrics?.length" class="space-y-1.5">
          <label class="block text-[11px] text-gray-500 dark:text-dark-400">指标卡片</label>
          <div v-for="(m, mi) in currentSlide.metrics" :key="mi" class="grid grid-cols-3 gap-1.5">
            <input
              :value="m.value"
              @input="updateMetric(mi, 'value', ($event.target as HTMLInputElement).value)"
              placeholder="数值"
              class="rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
            <input
              :value="m.label"
              @input="updateMetric(mi, 'label', ($event.target as HTMLInputElement).value)"
              placeholder="指标名"
              class="rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
            <input
              :value="m.desc || ''"
              @input="updateMetric(mi, 'desc', ($event.target as HTMLInputElement).value)"
              placeholder="说明"
              class="rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
          </div>
        </div>

        <!-- Notes editor -->
        <div>
          <label class="mb-1 block text-[11px] text-gray-500 dark:text-dark-400">演讲者备注</label>
          <textarea
            :value="currentSlide.notes || ''"
            @input="updateCurrentSlide({ notes: ($event.target as HTMLTextAreaElement).value })"
            rows="2"
            class="w-full rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
          />
        </div>
      </div>

      <!-- Prev / Next & Thumbnail strip -->
      <div class="mt-3 flex items-center justify-between gap-2">
        <button
          type="button"
          :disabled="activeIndex <= 0"
          @click="activeIndex--"
          class="inline-flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-700 transition hover:bg-gray-50 disabled:opacity-40 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
        >
          <Icon name="chevronLeft" size="xs" />
          <span>上一页</span>
        </button>

        <div class="flex flex-1 items-center gap-1.5 overflow-x-auto py-0.5">
          <button
            v-for="(sl, idx) in deck.slides"
            :key="idx"
            type="button"
            @click="activeIndex = idx"
            class="flex shrink-0 items-center gap-1 rounded-lg border px-2 py-1 text-[11px] font-medium transition"
            :class="
              activeIndex === idx
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300'
            "
          >
            <span class="opacity-60">{{ idx + 1 }}</span>
            <span class="max-w-[96px] truncate">{{ sl.title }}</span>
          </button>
        </div>

        <button
          type="button"
          :disabled="activeIndex >= deck.slides.length - 1"
          @click="activeIndex++"
          class="inline-flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-700 transition hover:bg-gray-50 disabled:opacity-40 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
        >
          <span>下一页</span>
          <Icon name="chevronRight" size="xs" />
        </button>
      </div>

      <!-- Speaker Notes -->
      <div
        v-if="showNotes && currentSlide?.notes"
        class="mt-3 rounded-xl border border-gray-200 bg-white px-3.5 py-2.5 text-xs leading-relaxed text-gray-600 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300"
      >
        <span class="font-semibold text-gray-800 dark:text-dark-100">演讲备注：</span>
        {{ currentSlide.notes }}
      </div>
    </div>

    <!-- Fullscreen presentation modal -->
    <Teleport to="body">
      <div
        v-if="fullscreen && currentSlide"
        class="fixed inset-0 z-50 flex flex-col items-center justify-center bg-black/92 p-4 sm:p-8"
        @click.self="fullscreen = false"
      >
        <div class="mb-3 flex w-full max-w-6xl items-center justify-between text-white">
          <div class="text-sm font-medium opacity-85">
            {{ deck.title }} · {{ activeIndex + 1 }} / {{ deck.slides.length }}
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="activeIndex <= 0"
              @click="activeIndex--"
              class="rounded-lg bg-white/10 px-3 py-1 text-xs hover:bg-white/20 disabled:opacity-30"
            >
              上一页
            </button>
            <button
              type="button"
              :disabled="activeIndex >= deck.slides.length - 1"
              @click="activeIndex++"
              class="rounded-lg bg-white/10 px-3 py-1 text-xs hover:bg-white/20 disabled:opacity-30"
            >
              下一页
            </button>
            <button
              type="button"
              @click="fullscreen = false"
              class="rounded-lg bg-white/15 px-3 py-1 text-xs hover:bg-white/25"
            >
              退出全屏 (Esc)
            </button>
          </div>
        </div>

        <div
          class="relative aspect-video w-full max-w-6xl overflow-hidden rounded-2xl border shadow-2xl"
          :style="stageStyle"
        >
          <div
            v-if="currentSlide.layout !== 'cover' && currentSlide.layout !== 'closing'"
            class="h-2 w-full"
            :style="{ backgroundColor: theme.accent }"
          />
          <div
            v-if="currentSlide.layout === 'cover'"
            class="flex h-full items-center gap-10 px-16 py-12"
          >
            <div class="h-3/5 w-2 shrink-0 rounded-full" :style="{ backgroundColor: theme.accent }" />
            <div class="flex-1 space-y-5">
              <div class="text-sm font-semibold uppercase tracking-widest" :style="{ color: theme.accent }">
                PRESENTATION
              </div>
              <h2 class="text-4xl font-bold leading-tight lg:text-5xl" :style="{ color: theme.coverText }">
                {{ currentSlide.title }}
              </h2>
              <p v-if="currentSlide.subtitle || deck.subtitle" class="text-lg lg:text-2xl" :style="{ color: theme.coverMuted }">
                {{ currentSlide.subtitle || deck.subtitle }}
              </p>
            </div>
            <img
              v-if="currentSlide.imageDataUrl"
              :src="currentSlide.imageDataUrl"
              alt="cover"
              class="h-4/5 w-2/5 shrink-0 rounded-2xl object-cover shadow-2xl"
            />
          </div>
          <div
            v-else-if="currentSlide.layout === 'closing'"
            class="flex h-full flex-col items-center justify-center px-16 text-center"
          >
            <div class="mb-6 h-1.5 w-24 rounded-full" :style="{ backgroundColor: theme.accent }" />
            <h2 class="text-5xl font-bold" :style="{ color: theme.coverText }">{{ currentSlide.title }}</h2>
            <p v-if="currentSlide.subtitle" class="mt-4 max-w-2xl text-xl" :style="{ color: theme.coverMuted }">
              {{ currentSlide.subtitle }}
            </p>
          </div>
          <div v-else class="flex h-[calc(100%-8px)] flex-col px-14 py-10">
            <h3 class="text-3xl font-bold" :style="{ color: theme.text }">{{ currentSlide.title }}</h3>
            <p v-if="currentSlide.subtitle" class="mt-1 text-base" :style="{ color: theme.muted }">{{ currentSlide.subtitle }}</p>
            <div class="mt-6 flex min-h-0 flex-1 gap-6">
              <div
                v-if="currentSlide.layout === 'two-column'"
                class="grid w-full grid-cols-2 gap-6"
              >
                <div class="rounded-2xl border p-6" :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }">
                  <div class="mb-3 text-lg font-bold" :style="{ color: theme.accent }">{{ currentSlide.leftTitle || '要点一' }}</div>
                  <ul class="space-y-3 text-base" :style="{ color: theme.text }">
                    <li v-for="(b, bi) in currentSlide.leftBullets || []" :key="bi">• {{ b }}</li>
                  </ul>
                </div>
                <div class="rounded-2xl border p-6" :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }">
                  <div class="mb-3 text-lg font-bold" :style="{ color: theme.accent }">{{ currentSlide.rightTitle || '要点二' }}</div>
                  <ul class="space-y-3 text-base" :style="{ color: theme.text }">
                    <li v-for="(b, bi) in currentSlide.rightBullets || []" :key="bi">• {{ b }}</li>
                  </ul>
                </div>
              </div>
              <div
                v-else-if="currentSlide.layout === 'metrics' && currentSlide.metrics?.length"
                class="grid w-full gap-5"
                :style="{ gridTemplateColumns: `repeat(${Math.min(currentSlide.metrics.length, 4)}, minmax(0, 1fr))` }"
              >
                <div
                  v-for="(m, mi) in currentSlide.metrics"
                  :key="mi"
                  class="flex flex-col justify-center rounded-2xl border p-6"
                  :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }"
                >
                  <div class="text-4xl font-extrabold" :style="{ color: theme.accent }">{{ m.value }}</div>
                  <div class="mt-2 text-lg font-semibold" :style="{ color: theme.text }">{{ m.label }}</div>
                  <div v-if="m.desc" class="mt-2 text-sm" :style="{ color: theme.muted }">{{ m.desc }}</div>
                </div>
              </div>
              <template v-else>
                <div class="flex-1 rounded-2xl border p-8" :style="{ backgroundColor: theme.cardBg, borderColor: theme.border }">
                  <ul class="space-y-4 text-lg" :style="{ color: theme.text }">
                    <li v-for="(b, bi) in currentSlide.bullets || []" :key="bi">• {{ b }}</li>
                  </ul>
                </div>
                <img
                  v-if="currentSlide.imageDataUrl"
                  :src="currentSlide.imageDataUrl"
                  alt="visual"
                  class="h-full w-2/5 shrink-0 rounded-2xl object-cover shadow-lg"
                />
              </template>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { PPT_THEMES, type PptDeck, type PptSlide, type PptThemeId } from './types'
import { exportDeckToPptx } from './pptExport'

const props = withDefaults(
  defineProps<{
    deck: PptDeck
    canEditWithAi?: boolean
    canIllustrate?: boolean
    busySlideIndex?: number | null
    busyAction?: 'regen' | 'illustrate' | null
  }>(),
  {
    canEditWithAi: false,
    canIllustrate: false,
    busySlideIndex: null,
    busyAction: null,
  }
)

const emit = defineEmits<{
  (e: 'update:deck', deck: PptDeck): void
  (e: 'regenerate-slide', payload: { slideIndex: number; instruction: string }): void
  (e: 'illustrate-slide', payload: { slideIndex: number }): void
}>()

const activeIndex = ref(0)
const activeTheme = ref<PptThemeId>(props.deck.theme || 'ocean')
const showNotes = ref(false)
const editMode = ref(false)
const showRegenBar = ref(false)
const regenInstruction = ref('')
const fullscreen = ref(false)
const exporting = ref(false)

watch(
  () => props.deck.theme,
  (t) => {
    if (t) activeTheme.value = t
  }
)

watch(
  () => props.deck.slides.length,
  (len) => {
    if (activeIndex.value >= len) {
      activeIndex.value = Math.max(0, len - 1)
    }
  }
)

const themeList = Object.values(PPT_THEMES)
const theme = computed(() => PPT_THEMES[activeTheme.value] || PPT_THEMES.ocean)
const currentSlide = computed(() => props.deck.slides[activeIndex.value] || props.deck.slides[0])

const stageStyle = computed(() => {
  const isDarkSlide = currentSlide.value?.layout === 'cover' || currentSlide.value?.layout === 'closing'
  return {
    backgroundColor: isDarkSlide ? theme.value.coverBg : theme.value.bg,
    borderColor: theme.value.border,
  }
})

function cloneDeck(): PptDeck {
  return JSON.parse(JSON.stringify(props.deck)) as PptDeck
}

function selectTheme(id: PptThemeId) {
  activeTheme.value = id
  const next = cloneDeck()
  next.theme = id
  emit('update:deck', next)
}

function updateCurrentSlide(patch: Partial<PptSlide>) {
  const next = cloneDeck()
  const sl = next.slides[activeIndex.value]
  if (!sl) return
  Object.assign(sl, patch)
  if (activeIndex.value === 0 && typeof patch.title === 'string' && patch.title.trim()) {
    next.title = patch.title.trim()
  }
  emit('update:deck', next)
}

function updateBullet(field: 'bullets' | 'leftBullets' | 'rightBullets', idx: number, val: string) {
  const next = cloneDeck()
  const sl = next.slides[activeIndex.value]
  if (!sl) return
  const arr = [...(sl[field] || [])]
  arr[idx] = val
  sl[field] = arr
  emit('update:deck', next)
}

function addBullet(field: 'bullets' | 'leftBullets' | 'rightBullets') {
  const next = cloneDeck()
  const sl = next.slides[activeIndex.value]
  if (!sl) return
  sl[field] = [...(sl[field] || []), '新要点']
  emit('update:deck', next)
}

function removeBullet(field: 'bullets' | 'leftBullets' | 'rightBullets', idx: number) {
  const next = cloneDeck()
  const sl = next.slides[activeIndex.value]
  if (!sl) return
  sl[field] = (sl[field] || []).filter((_, i) => i !== idx)
  emit('update:deck', next)
}

function updateMetric(idx: number, field: 'value' | 'label' | 'desc', val: string) {
  const next = cloneDeck()
  const sl = next.slides[activeIndex.value]
  if (!sl?.metrics?.[idx]) return
  sl.metrics[idx][field] = val
  emit('update:deck', next)
}

function submitRegenSlide() {
  emit('regenerate-slide', {
    slideIndex: activeIndex.value,
    instruction: regenInstruction.value.trim(),
  })
  regenInstruction.value = ''
  showRegenBar.value = false
}

function handleFullscreenKeydown(e: KeyboardEvent) {
  if (!fullscreen.value) return
  if (e.key === 'Escape') fullscreen.value = false
  else if (e.key === 'ArrowLeft' && activeIndex.value > 0) activeIndex.value--
  else if (e.key === 'ArrowRight' && activeIndex.value < props.deck.slides.length - 1) activeIndex.value++
}

watch(fullscreen, (val) => {
  if (val) window.addEventListener('keydown', handleFullscreenKeydown)
  else window.removeEventListener('keydown', handleFullscreenKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleFullscreenKeydown)
})

const handleExport = async () => {
  if (exporting.value) return
  exporting.value = true
  try {
    await exportDeckToPptx(props.deck, activeTheme.value)
  } finally {
    exporting.value = false
  }
}
</script>
