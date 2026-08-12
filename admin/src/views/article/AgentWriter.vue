<template>
  <div class="agent-writer-page">
    <header class="agent-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" circle @click="handleCancel" title="返回文章列表" />
        <div>
          <div class="page-title">Agent 写作及排版</div>
          <div class="page-subtitle">先整理素材，再确认大纲，最后生成可编辑草稿</div>
        </div>
      </div>
      <el-tag :type="generating ? 'warning' : stage === 'review' ? 'success' : 'info'">
        {{ statusText }}
      </el-tag>
    </header>

    <main class="agent-main">
      <el-steps :active="stepIndex" finish-status="success" align-center class="agent-steps">
        <el-step title="素材与 brief" description="告诉 Agent 你想写什么" />
        <el-step title="确认大纲" description="检查结构和事实范围" />
        <el-step title="审阅草稿" description="交给现有编辑器继续修改" />
      </el-steps>

      <section v-if="stage === 'materials' || stage === 'outline'" class="workspace-grid">
        <el-card class="panel materials-panel" shadow="never">
          <template #header>
            <div class="panel-heading">
              <span>1. 输入素材与内容 brief</span>
              <el-tag size="small" type="info">MVP 支持文本、Markdown、TXT</el-tag>
            </div>
          </template>

          <el-form label-position="top">
            <el-form-item label="主题 / 核心问题" required>
              <el-input
                v-model="brief.topic"
                placeholder="例如：写一篇介绍本地部署 FlecBlog 的教程"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>
            <div class="brief-row">
              <el-form-item label="目标读者">
                <el-input v-model="brief.audience" placeholder="例如：刚开始写博客的开发者" />
              </el-form-item>
              <el-form-item label="文章目的">
                <el-input v-model="brief.purpose" placeholder="例如：帮助读者完成部署" />
              </el-form-item>
            </div>
            <div class="brief-row">
              <el-form-item label="语气与风格">
                <el-input v-model="brief.tone" placeholder="例如：清晰、实用、少废话" />
              </el-form-item>
              <el-form-item label="期望篇幅">
                <el-input v-model="brief.length" placeholder="例如：1500 字左右" />
              </el-form-item>
            </div>
            <el-form-item label="关键词 / 必须包含的观点">
              <el-input
                v-model="brief.keywords"
                type="textarea"
                :rows="2"
                placeholder="用逗号分隔关键词，或写下必须覆盖的观点"
              />
            </el-form-item>
            <el-form-item label="你提供的素材" required>
              <el-input
                v-model="materials"
                type="textarea"
                :rows="12"
                placeholder="把已有笔记、资料、访谈记录、链接摘要等粘贴到这里。Agent 只会依据你确认的素材写作。"
              />
            </el-form-item>
            <div class="file-input-row">
              <input ref="fileInput" type="file" accept=".txt,.md,.markdown" multiple hidden @change="handleFiles" />
              <el-button :icon="DocumentAdd" @click="fileInput?.click()">添加文本文件</el-button>
              <span class="file-hint">文件内容会追加到素材框，不会自动上传到服务器</span>
            </div>
          </el-form>

          <div class="panel-footer">
            <el-button type="primary" :loading="generating" @click="handleGenerateOutline">
              {{ generating && generatingStage === 'outline' ? '正在生成大纲...' : '生成大纲' }}
            </el-button>
          </div>
        </el-card>

        <el-card v-if="stage === 'outline'" class="panel result-panel" shadow="never">
          <template #header>
            <div class="panel-heading">
              <span>2. 人工确认大纲</span>
              <el-tag size="small" type="warning">确认后才会生成正文</el-tag>
            </div>
          </template>
          <el-input
            v-model="outline"
            type="textarea"
            class="result-editor"
            :rows="22"
            placeholder="大纲会流式出现在这里，你可以直接修改"
          />
          <div class="panel-footer result-actions">
            <el-button @click="handleGenerateOutline" :loading="generating">重新生成</el-button>
            <el-button type="primary" :disabled="!outline.trim() || generating" @click="confirmOutline">
              我已确认大纲，继续生成正文
            </el-button>
          </div>
        </el-card>
      </section>

      <section v-if="stage === 'draft' || stage === 'review'" class="draft-layout">
        <el-card class="panel outline-summary" shadow="never">
          <template #header><span>已确认大纲</span></template>
          <pre>{{ outline }}</pre>
          <el-button text type="primary" @click="stage = 'outline'">返回修改大纲</el-button>
        </el-card>

        <el-card class="panel draft-panel" shadow="never">
          <template #header>
            <div class="panel-heading">
              <span>3. 正文草稿</span>
              <el-tag size="small" :type="generating ? 'warning' : 'success'">
                {{ generating && generatingStage === 'draft' ? '流式生成中' : '可编辑' }}
              </el-tag>
            </div>
          </template>
          <el-input
            v-model="draft"
            type="textarea"
            class="result-editor"
            :rows="25"
            placeholder="正文会流式出现在这里"
          />
          <div class="panel-footer result-actions">
            <el-button @click="handleGenerateDraft" :loading="generating">
              {{ generating ? '正在生成...' : '重新生成正文' }}
            </el-button>
            <el-button type="primary" :loading="applying" :disabled="!draft.trim() || generating" @click="applyToEditor">
              {{ applying ? '准备编辑器...' : '确认草稿并进入文章编辑器' }}
            </el-button>
          </div>
        </el-card>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { ArrowLeft, DocumentAdd } from '@element-plus/icons-vue';
import { streamAgentGeneration, type AgentStage } from '@/api/agent';
import { generateSummary, generateTitle } from '@/api/ai';

const router = useRouter();
const fileInput = ref<HTMLInputElement>();
const materials = ref('');
const outline = ref('');
const draft = ref('');
const stage = ref<'materials' | 'outline' | 'draft' | 'review'>('materials');
const generating = ref(false);
const applying = ref(false);
const generatingStage = ref<AgentStage | null>(null);
const abortController = ref<AbortController | null>(null);

const brief = ref({
  topic: '',
  audience: '',
  purpose: '',
  tone: '',
  length: '',
  keywords: '',
});

const stepIndex = computed(() => {
  if (stage.value === 'materials') return 0;
  if (stage.value === 'outline') return 1;
  return 2;
});

const statusText = computed(() => {
  if (generating.value) return generatingStage.value === 'outline' ? '大纲生成中' : '正文生成中';
  if (stage.value === 'outline') return '等待确认大纲';
  if (stage.value === 'review') return '等待进入编辑器';
  return '准备开始';
});

const briefText = computed(() => {
  return Object.entries(brief.value)
    .filter(([, value]) => value.trim())
    .map(([key, value]) => `${key}: ${value.trim()}`)
    .join('\n');
});

const runStream = async (streamStage: AgentStage) => {
  if (!materials.value.trim() || !brief.value.topic.trim()) {
    ElMessage.warning('请先填写主题和素材');
    return;
  }
  generating.value = true;
  generatingStage.value = streamStage;
  abortController.value?.abort();
  abortController.value = new AbortController();
  if (streamStage === 'outline') outline.value = '';
  else draft.value = '';

  try {
    await streamAgentGeneration(
      {
        stage: streamStage,
        materials: materials.value.trim(),
        brief: briefText.value,
        outline: outline.value,
      },
      {
        onToken: content => {
          if (streamStage === 'outline') outline.value += content;
          else draft.value += content;
        },
      },
      abortController.value.signal
    );
    stage.value = streamStage === 'outline' ? 'outline' : 'review';
    ElMessage.success(streamStage === 'outline' ? '大纲生成完成，请确认后继续' : '正文生成完成，请审阅');
  } catch (error: any) {
    if (error?.name !== 'AbortError') ElMessage.error(error?.message || 'Agent 生成失败');
  } finally {
    generating.value = false;
    generatingStage.value = null;
  }
};

const handleGenerateOutline = () => runStream('outline');

const confirmOutline = () => {
  if (!outline.value.trim()) return;
  stage.value = 'draft';
  void runStream('draft');
};

const handleGenerateDraft = () => runStream('draft');

const handleFiles = async (event: Event) => {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files || []);
  for (const file of files) {
    try {
      materials.value += `${materials.value.trim() ? '\n\n' : ''}【${file.name}】\n${await file.text()}`;
    } catch {
      ElMessage.error(`读取文件失败：${file.name}`);
    }
  }
  input.value = '';
};

const applyToEditor = async () => {
  if (!draft.value.trim()) return;
  applying.value = true;
  try {
    const [titleResult, summaryResult] = await Promise.allSettled([
      generateTitle({ content: draft.value }),
      generateSummary({ content: draft.value }),
    ]);
    const title = titleResult.status === 'fulfilled' ? titleResult.value.title : brief.value.topic.trim();
    const summary = summaryResult.status === 'fulfilled' ? summaryResult.value.summary : '';
    sessionStorage.setItem(
      'flec-agent-draft',
      JSON.stringify({ title, content: draft.value, summary, ai_summary: '', brief: briefText.value })
    );
    stage.value = 'review';
    ElMessage.success('草稿已准备好，即将进入现有文章编辑器');
    await router.push('/articles/create');
  } catch (error: any) {
    ElMessage.error(error?.message || '准备编辑器失败');
  } finally {
    applying.value = false;
  }
};

const handleCancel = () => {
  abortController.value?.abort();
  router.push('/articles');
};

onBeforeUnmount(() => abortController.value?.abort());
</script>

<style scoped lang="scss">
.agent-writer-page {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--el-bg-color-page);
}

.agent-header {
  min-height: 72px;
  padding: 12px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.header-left,
.panel-heading,
.file-input-row,
.result-actions {
  display: flex;
  align-items: center;
}

.header-left { gap: 14px; }
.page-title { font-size: 18px; font-weight: 600; }
.page-subtitle { margin-top: 4px; color: var(--el-text-color-secondary); font-size: 12px; }

.agent-main {
  flex: 1;
  min-height: 0;
  padding: 22px;
  overflow: auto;
}

.agent-steps { max-width: 900px; margin: 0 auto 24px; }
.workspace-grid { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 18px; max-width: 1400px; margin: 0 auto; }
.draft-layout { display: grid; grid-template-columns: 280px minmax(0, 1fr); gap: 18px; max-width: 1400px; margin: 0 auto; }
.panel { border-radius: 10px; }
.panel-heading { justify-content: space-between; gap: 12px; font-weight: 600; }
.brief-row { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.file-input-row { gap: 10px; margin-top: -4px; }
.file-hint { color: var(--el-text-color-secondary); font-size: 12px; }
.panel-footer { display: flex; justify-content: flex-end; margin-top: 8px; }
.result-actions { justify-content: flex-end; gap: 10px; }
.result-editor :deep(textarea) { min-height: 420px; font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; line-height: 1.65; }
.outline-summary pre { max-height: 560px; margin: 0 0 12px; overflow: auto; white-space: pre-wrap; color: var(--el-text-color-regular); font: inherit; line-height: 1.65; }

@media (max-width: 900px) {
  .workspace-grid, .draft-layout { grid-template-columns: 1fr; }
  .agent-main { padding: 14px; }
}

@media (max-width: 600px) {
  .agent-header { padding: 10px 14px; }
  .page-subtitle { display: none; }
  .brief-row { grid-template-columns: 1fr; gap: 0; }
  .result-actions { flex-wrap: wrap; }
  .result-actions .el-button { flex: 1; }
}
</style>
