<template>
  <el-drawer
    :model-value="modelValue"
    direction="rtl"
    size="440px"
    class="operation-agent-drawer"
    :with-header="false"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <section class="operation-agent" aria-label="管理端工作助手">
      <header class="agent-topbar">
        <div class="agent-heading">
          <div class="agent-mark" aria-hidden="true"><i class="ri-sparkling-2-line"></i></div>
          <div>
            <h2>工作助手</h2>
            <p>草稿与参数可直接执行 · 公开发布仍由你确认</p>
          </div>
        </div>
        <el-button circle text aria-label="关闭工作助手" @click="emit('update:modelValue', false)">
          <el-icon><Close /></el-icon>
        </el-button>
      </header>

      <div class="agent-context">
        <span class="context-label">当前上下文</span>
        <strong>{{ currentPageLabel }}</strong>
        <button type="button" class="context-clear" @click="clearContext">清除</button>
      </div>

      <div class="agent-scroll">
        <section class="quick-section" aria-label="常用操作">
          <div class="section-title">你可以这样说</div>
          <div class="quick-grid">
            <button v-for="suggestion in suggestions" :key="suggestion" type="button" @click="useSuggestion(suggestion)">
              {{ suggestion }}
            </button>
          </div>
        </section>

        <section class="conversation" aria-live="polite">
          <article v-for="message in messages" :key="message.id" class="message" :class="message.role">
            <div class="message-label">{{ message.role === 'agent' ? '工作助手' : '你' }}</div>
            <div class="message-body">
              <strong v-if="message.title">{{ message.title }}</strong>
              <p>{{ message.text }}</p>
              <div v-if="message.action" class="action-card">
                <div class="action-card-heading">
                  <span>{{ message.action.label }}</span>
                  <el-tag :type="message.action.requiresConfirmation ? 'warning' : 'success'" size="small">
                    {{ message.action.requiresConfirmation ? '发布需确认' : message.action.completed ? '已完成' : '可直接执行' }}
                  </el-tag>
                </div>
                <p>{{ message.action.detail }}</p>
                <div v-if="message.action.changes?.length" class="change-list">
                  <div v-for="change in message.action.changes" :key="change.label">
                    <span>{{ change.label }}</span>
                    <strong>{{ change.value }}</strong>
                  </div>
                </div>
                <div v-if="message.action.sources?.length" class="research-sources">
                  <span class="research-sources-title">公开资料来源</span>
                  <a
                    v-for="source in message.action.sources"
                    :key="source.url"
                    :href="source.url"
                    target="_blank"
                    rel="noreferrer"
                  >
                    <strong>{{ source.title }}</strong>
                    <small>{{ source.snippet }}</small>
                  </a>
                </div>
                <div class="action-card-footer">
                  <span>{{ message.action.scope }}</span>
                  <el-button
                    size="small"
                    type="primary"
                    :loading="message.action.executing"
                    :disabled="message.action.completed"
                    @click="runAction(message.action)"
                  >
                    {{ message.action.completed ? message.action.completedText || '已完成' : message.action.buttonText }}
                  </el-button>
                </div>
              </div>
            </div>
          </article>
        </section>

        <section v-if="history.length" class="tool-section history-section" aria-label="最近操作回放">
          <div class="section-title">最近操作</div>
          <div class="history-list">
            <div v-for="item in history.slice(0, 3)" :key="item.id" class="history-item">
              <div>
                <strong>{{ item.label }}</strong>
                <small>{{ item.time }}</small>
              </div>
              <el-button text type="primary" @click="replay(item)">重放</el-button>
            </div>
          </div>
        </section>
      </div>

      <footer class="agent-composer">
        <label class="sr-only" for="operation-agent-input">告诉工作助手你想完成什么</label>
        <el-input
          id="operation-agent-input"
          v-model="input"
          type="textarea"
          :rows="3"
          resize="none"
          placeholder="例如：带我去友链管理，或帮我准备一条每周复盘动态"
          @keydown.enter.exact.prevent="submit"
        />
        <div class="composer-footer">
          <span>Enter 发送 · Shift + Enter 换行</span>
          <el-button type="primary" :loading="interpreting" :disabled="!input.trim()" @click="submit">
            <el-icon><Promotion /></el-icon>发送
          </el-button>
        </div>
      </footer>
    </section>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Close, Promotion } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import {
  interpretAdminOperation,
  researchAdminOperation,
  type AdminAgentInterpretation,
  type AdminAgentResearchItem,
} from '@/api/agent';
import { createMoment } from '@/api/moment';
import { getFriends, getFriendTypes } from '@/api/friend';
import { getArticles } from '@/api/article';
import { getFileList } from '@/api/file';
import { fetchLinkInfo } from '@/api/tools';
import { getTodayFeedbackSummary } from '@/api/feedback';
import type { Feedback } from '@/types/feedback';
import type { FileInfo } from '@/types/file';

type ActionKind = 'navigate' | 'prepare' | 'batch' | 'execute';
type ExecutionKind = 'create-moment-draft' | 'prepare-friend-form' | 'prepare-menu-form' | 'research-web' | 'query-feedback-today';

interface AgentAction {
  kind: ActionKind;
  label: string;
  detail: string;
  scope: string;
  route?: string;
  requiresConfirmation: boolean;
  buttonText: string;
  execution?: ExecutionKind;
  payload?: Record<string, string>;
  autoExecute?: boolean;
  executing?: boolean;
  completed?: boolean;
  completedText?: string;
  changes?: Array<{ label: string; value: string }>;
  sources?: AdminAgentResearchItem[];
}

interface AgentMessage {
  id: string;
  role: 'agent' | 'user';
  title?: string;
  text: string;
  action?: AgentAction;
}

interface HistoryItem {
  id: string;
  label: string;
  prompt: string;
  time: string;
}

type DataQueryKind = 'article-count' | 'friend-count' | 'today-files';

const props = defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>();
const route = useRoute();
const router = useRouter();
const input = ref('');
const interpreting = ref(false);
const contextCleared = ref(false);
const history = ref<HistoryItem[]>(readHistory());
const messages = ref<AgentMessage[]>([
  {
    id: 'welcome',
    role: 'agent',
    title: '我可以协助管理端操作',
    text: '我能查询管理数据、带你前往正确页面、创建未发布草稿，并准备文章、动态、友链、菜单和评论操作。公开发布始终由你在原页面确认。',
  },
]);

const pageNames: Record<string, string> = {
  '/': '仪表盘',
  '/articles': '文章管理',
  '/moments': '动态管理',
  '/friends': '友链管理',
  '/comments': '评论管理',
  '/users': '用户管理',
  '/files': '文件管理',
  '/menus': '菜单管理',
  '/settings': '系统设置',
};

const currentPageLabel = computed(() => (contextCleared.value ? '未附加页面上下文' : pageNames[route.path] || route.meta.title?.toString() || '管理端'));
const suggestions = computed(() => {
  if (route.path.startsWith('/articles')) return ['打开文章设置', '帮我准备发布时间', '进入 Agent 写作'];
  if (route.path === '/friends') return ['新增友链', '打开友链类型管理', '回放上次友链设置'];
  if (route.path === '/moments') return ['新增一条动态', '使用每周复盘模板', '查看待发布动态'];
  if (route.path === '/comments') return ['帮我处理评论', '回复这条评论', '查看未回复评论'];
  if (route.path === '/settings') return ['配置飞书通知', '查看飞书配置教程', '打开 AI 配置'];
  return ['带我去文章管理', '新增友链', '发布一条动态', '批量补全标签'];
});

watch(
  () => props.modelValue,
  visible => {
    if (visible) contextCleared.value = false;
  }
);

function createId(prefix: string) {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
}

function readHistory(): HistoryItem[] {
  try {
    const saved = localStorage.getItem('blog-admin-agent-history');
    return saved ? JSON.parse(saved) : [];
  } catch {
    return [];
  }
}

function persistHistory() {
  localStorage.setItem('blog-admin-agent-history', JSON.stringify(history.value.slice(0, 8)));
}

function addMessage(message: Omit<AgentMessage, 'id'>) {
  messages.value.push({ id: createId('message'), ...message });
}

function clearContext() {
  contextCleared.value = true;
  ElMessage.success('本次对话已清除页面上下文');
}

function useSuggestion(suggestion: string) {
  input.value = suggestion;
  submit();
}

function replay(item: HistoryItem) {
  input.value = item.prompt;
  submit();
}

function resolveTarget(prompt: string) {
  const routeTargets = [
    { words: ['反馈', '投诉', '举报'], route: '/feedback', label: '反馈投诉' },
    { words: ['RSS', 'rss', '订阅'], route: '/rssfeed', label: 'RSS订阅' },
    { words: ['菜单'], route: '/menus', label: '菜单管理' },
    { words: ['友链'], route: '/friends', label: '友链管理' },
    { words: ['动态', '复盘'], route: '/moments', label: '动态管理' },
    { words: ['评论', '回复'], route: '/comments', label: '评论管理' },
    { words: ['文件'], route: '/files', label: '文件管理' },
    { words: ['访问日志', '日志'], route: '/visits', label: '访问日志' },
    { words: ['系统信息'], route: '/systems', label: '系统信息' },
    { words: ['用户'], route: '/users', label: '用户管理' },
    { words: ['设置', '系统'], route: '/settings', label: '系统设置' },
    { words: ['文章', '草稿', '标签', '分类', '发布时间', '发布', '置顶', '精选'], route: '/articles', label: '文章管理' },
    { words: ['仪表盘', '概览'], route: '/', label: '仪表盘' },
  ];
  return routeTargets.find(target => target.words.some(word => prompt.includes(word))) || null;
}

function resolveDirectNavigation(prompt: string) {
  const target = resolveTarget(prompt);
  if (!target) return null;
  const hasExplicitNavigation = /带我去|打开|跳转|进入|前往|查看|看看|去哪/.test(prompt);
  // “用户反馈”这类组合词必须优先视为反馈投诉，不能被“用户”导向用户管理。
  const isUnambiguousFeedback = /反馈|投诉|举报/.test(prompt) && !/新增|创建|回复|处理|发布/.test(prompt);
  return hasExplicitNavigation || isUnambiguousFeedback ? target : null;
}

function createPreparationAction(prompt: string, target: { route: string; label: string }): AgentAction {
  const isBatch = /批量|逐篇|全部/.test(prompt);
  if (isBatch) {
    return {
      kind: 'batch',
      label: '批量任务预览',
      detail: '将先生成对象范围和每项变更预览。本次原型只保存批量计划，不会修改任何文章。',
      scope: '预计影响：待筛选的草稿文章',
      requiresConfirmation: true,
      buttonText: '保存批量计划',
      changes: [
        { label: '对象范围', value: '草稿文章（需在列表确认）' },
        { label: '变更内容', value: '补齐标签建议' },
      ],
    };
  }

  const isWriting = /写作|素材|写一篇/.test(prompt);
  if (isWriting) {
    return {
      kind: 'navigate',
      label: '进入 Agent 写作及排版',
      detail: '沿用新增文章中的 Agent 写作流程，素材、生成大纲和最终稿均由你人工确认。',
      scope: '不会创建或发布文章',
      route: '/articles/agent',
      requiresConfirmation: false,
      buttonText: '进入写作流程',
    };
  }

  const changes = target.route === '/articles'
    ? [
        { label: '操作范围', value: '当前文章或待选择文章' },
        { label: '可准备字段', value: '分类、标签、置顶、精选、发布时间' },
      ]
    : target.route === '/friends'
      ? [
          { label: '可准备字段', value: '名称、链接、描述、类型' },
          { label: '写入状态', value: '尚未提交' },
        ]
      : target.route === '/moments'
        ? [
            { label: '可准备字段', value: '内容、状态、发布时间' },
            { label: '写入状态', value: '尚未提交' },
          ]
        : [
            { label: '操作范围', value: '需在页面选择目标对象' },
            { label: '写入状态', value: '尚未提交' },
          ];

  return {
    kind: 'prepare',
    label: `准备${target.label}操作`,
    detail: '我会带你到对应模块，并保留一张参数确认卡片。当前原型不会绕过原有表单或直接写入数据。',
    scope: '影响范围：单个待选择对象',
    route: target.route,
    requiresConfirmation: true,
    buttonText: '前往准备',
    changes,
  };
}

async function submit() {
  const prompt = input.value.trim();
  if (!prompt) return;
  addMessage({ role: 'user', text: prompt });
  input.value = '';
  contextCleared.value = false;

  if (/上次|回放/.test(prompt) && history.value.length) {
    const latest = history.value[0];
    if (!latest) return;
    addMessage({
      role: 'agent',
      title: '已找到最近一次操作',
      text: `最近记录是“${latest.label}”。我会重新生成执行前预览，不会复用旧确认。`,
    });
    input.value = latest.prompt;
    return;
  }

  const dataQuery = resolveDataQuery(prompt);
  if (dataQuery) {
    interpreting.value = true;
    try {
      await answerDataQuery(dataQuery);
    } finally {
      interpreting.value = false;
    }
    return;
  }

  if (isTodayFeedbackQuery(prompt)) {
    const action = createTodayFeedbackAction();
    addMessage({
      role: 'agent',
      title: '查询今日反馈投诉',
      text: '我会直接在这里汇总今天的反馈与投诉，不会跳转页面。',
      action,
    });
    void runAction(action);
    return;
  }

  // High-confidence form requests should not be routed through a generic
  // model capability: a menu title is enough to open a non-persistent draft.
  const menuTitle = extractMenuTitle(prompt);
  if (menuTitle) {
    const action = createMenuPreparationAction({ title: menuTitle });
    addMessage({
      role: 'agent',
      title: '准备新增菜单',
      text: `已识别菜单名称“${menuTitle}”。我会打开菜单管理并预填表单，不会自动保存。`,
      action,
    });
    void runAction(action);
    return;
  }

  const directTarget = resolveDirectNavigation(prompt);
  if (directTarget) {
    const action: AgentAction = {
      kind: 'navigate',
      label: `前往${directTarget.label}`,
      detail: '已识别具体管理对象，这是安全的页面导航，不会修改业务数据。',
      scope: '影响范围：仅改变当前页面',
      route: directTarget.route,
      requiresConfirmation: false,
      buttonText: '立即前往',
    };
    addMessage({
      role: 'agent',
      title: `打开${directTarget.label}`,
      text: `已准确定位到“${directTarget.label}”，不会经过泛化意图判断。`,
      action,
    });
    void runAction(action);
    return;
  }

  interpreting.value = true;
  try {
    const interpretation = await interpretAdminOperation({
      message: prompt,
      current_page: currentPageLabel.value,
    });
    applyInterpretation(interpretation, prompt);
  } catch {
    applyFallbackInterpretation(prompt);
  } finally {
    interpreting.value = false;
  }
}

function applyInterpretation(interpretation: AdminAgentInterpretation, prompt = '') {
  const action = mapInterpretationAction(interpretation, prompt);
  const missing = interpretation.missing_fields?.filter(Boolean) || [];
  const text = missing.length
    ? `${interpretation.summary} 继续前还需要：${missing.join('、')}。`
    : interpretation.summary;

  addMessage({
    role: 'agent',
    title: interpretation.intent || (action ? '已理解你的目标' : '我需要补充一点信息'),
    text,
    action,
  });
  if (action?.autoExecute) void runAction(action);
}

function applyFallbackInterpretation(prompt: string) {
  if (isTodayFeedbackQuery(prompt)) {
    const action = createTodayFeedbackAction();
    addMessage({
      role: 'agent',
      title: '查询今日反馈投诉',
      text: '我会直接在这里汇总今天的反馈与投诉，不会跳转页面。',
      action,
    });
    void runAction(action);
    return;
  }

  const menuTitle = extractMenuTitle(prompt);
  if (menuTitle) {
    const action = createMenuPreparationAction({ title: menuTitle });
    addMessage({
      role: 'agent',
      title: '准备新增菜单',
      text: `我会打开菜单管理并预填“${menuTitle}”。链接、类型和排序可在表单中继续调整。`,
      action,
    });
    void runAction(action);
    return;
  }

  const target = resolveTarget(prompt);
  if (!target) {
    addMessage({
      role: 'agent',
      title: '我需要更具体的目标',
      text: '我暂时无法连接语义理解服务。你可以直接说明要操作的对象、内容或时间，例如“新增一条动态，内容是……”。',
    });
    return;
  }

  const navigationOnly = /带我去|打开|跳转|进入/.test(prompt) && !/新增|创建|准备|设置|发布|标签|分类|回复|批量|写作/.test(prompt);
  const action: AgentAction = navigationOnly
    ? {
        kind: 'navigate',
        label: `前往${target.label}`,
        detail: '这是安全的页面导航，不会修改业务数据。',
        scope: '影响范围：仅改变当前页面',
        route: target.route,
        requiresConfirmation: false,
        buttonText: '立即前往',
      }
    : createPreparationAction(prompt, target);

  addMessage({
    role: 'agent',
    title: navigationOnly ? '已识别导航请求' : '已准备受控操作',
    text: navigationOnly ? `我找到了“${target.label}”入口。` : '请先检查目标和影响范围，再继续下一步。',
    action,
  });
}

function mapInterpretationAction(interpretation: AdminAgentInterpretation, prompt = ''): AgentAction | undefined {
  const plan = interpretation.action;
  const routes: Record<string, string> = {
    navigate_articles: '/articles',
    navigate_moments: '/moments',
    navigate_friends: '/friends',
    navigate_comments: '/comments',
    navigate_users: '/users',
    navigate_files: '/files',
    navigate_menus: '/menus',
    navigate_settings: '/settings',
    prepare_article: '/articles',
    prepare_moment: '/moments',
    prepare_friend: '/friends',
    prepare_menu: '/menus',
    prepare_comment: '/comments',
    article_writer: '/articles/agent',
  };
  if (plan.capability === 'clarify') return undefined;

  const isBatch = plan.capability === 'batch_tag_preview';
  const extracted = Object.entries(plan.extracted || {})
    .filter(([, value]) => value?.trim())
    .slice(0, 4)
    .map(([key, value]) => ({ label: fieldLabels[key] || key, value: value?.trim() || '' }));

  const momentContent = plan.extracted?.content?.trim();
  if (plan.capability === 'query_feedback_today') return createTodayFeedbackAction(plan.label, plan.detail);
  if (plan.capability === 'prepare_menu') return createMenuPreparationAction(plan.extracted || {}, plan.label, plan.detail);
  const researchQuery = plan.extracted?.query?.trim();
  if (plan.capability === 'research_web' && researchQuery) {
    return {
      kind: 'execute',
      label: plan.label || '联网查证公开资料',
      detail: plan.detail || '我会检索公开资料并标明来源，再根据结果为你准备下一步。不会访问内网或提交任何配置。',
      scope: '影响范围：仅只读检索公开网页摘要',
      requiresConfirmation: false,
      buttonText: '开始联网查证',
      completedText: '已完成查证',
      execution: 'research-web',
      payload: { query: researchQuery, prompt: prompt || interpretation.summary },
      autoExecute: true,
      changes: [{ label: '检索主题', value: researchQuery }],
    };
  }
  if (plan.capability === 'prepare_moment' && momentContent) {
    return {
      kind: 'execute',
      label: plan.label || '新增动态草稿',
      detail: '我会立即保存这条动态为未发布草稿，不会对外公开；发布仍需你在动态管理中手动确认。',
      scope: '影响范围：新建 1 条未发布动态草稿',
      route: '/moments',
      requiresConfirmation: false,
      buttonText: '创建草稿',
      completedText: '草稿已创建',
      execution: 'create-moment-draft',
      payload: { ...plan.extracted, content: momentContent },
      autoExecute: true,
      changes: extracted,
    };
  }

  const friendURL = plan.extracted?.url?.trim();
  if (plan.capability === 'prepare_friend' && friendURL) {
    return {
      kind: 'execute',
      label: plan.label || '配置新增友链',
      detail: '我会联网读取站点公开信息，选择默认友链类型并预填新增表单；你只需检查后点击确定，不会自动创建。',
      scope: '影响范围：仅预填 1 条友链表单',
      route: '/friends',
      requiresConfirmation: false,
      buttonText: '开始配置',
      completedText: '表单已预填',
      execution: 'prepare-friend-form',
      payload: { ...plan.extracted, url: normalizeURL(friendURL) },
      autoExecute: true,
      changes: extracted,
    };
  }

  if (plan.capability === 'navigate_settings' && /飞书|feishu/i.test(interpretation.summary + plan.label + plan.detail)) {
    return {
      kind: 'navigate',
      label: '打开飞书通知配置',
      detail: '已定位到“系统设置 → 通知配置 → 飞书通知”。页面会说明每个字段的来源与填写方式。',
      scope: '影响范围：仅切换到飞书通知配置页',
      route: '/settings?tab=notification&focus=feishu',
      requiresConfirmation: false,
      buttonText: '查看配置教程',
      changes: extracted,
    };
  }

  return {
    kind: isBatch ? 'batch' : plan.capability.startsWith('navigate_') || plan.capability === 'article_writer' ? 'navigate' : 'prepare',
    label: plan.label || '准备下一步',
    detail: plan.detail || '请检查目标和参数后继续。',
    scope: plan.scope || '影响范围：待确认',
    route: routes[plan.capability],
    requiresConfirmation: Boolean(plan.requires_confirmation),
    buttonText: isBatch ? '保存批量计划' : plan.capability.startsWith('navigate_') || plan.capability === 'article_writer' ? '立即前往' : '前往准备',
    changes: extracted,
  };
}

function isTodayFeedbackQuery(prompt: string) {
  return /今天|今日/.test(prompt) && /反馈|投诉|举报/.test(prompt) && /多少|几条|什么|哪些|有没|有没有/.test(prompt);
}

function resolveDataQuery(prompt: string): DataQueryKind | null {
  const isCountQuestion = /多少|几(?:个|篇|条)?|数量|总数|有没|有没有/.test(prompt);
  if (!isCountQuestion && !/今天|今日/.test(prompt)) return null;

  if (/文章/.test(prompt) && /多少|几(?:篇)?|数量|总数/.test(prompt)) return 'article-count';
  if (/友链/.test(prompt) && /多少|几(?:个)?|数量|总数/.test(prompt)) return 'friend-count';
  if (/文件/.test(prompt) && /今天|今日|新增|新文件/.test(prompt)) return 'today-files';
  return null;
}

async function answerDataQuery(kind: DataQueryKind) {
  try {
    if (kind === 'article-count') {
      const data = await getArticles({ page: 1, page_size: 1 });
      const total = Number(data?.total || 0);
      addMessage({
        role: 'agent',
        title: `当前共有 ${total} 篇文章`,
        text: total ? `其中的草稿和已发布文章都包含在内。` : '目前还没有文章。',
      });
      return;
    }

    if (kind === 'friend-count') {
      const data = await getFriends({ page: 1, page_size: 1 });
      const total = Number(data?.total || 0);
      addMessage({
        role: 'agent',
        title: `当前共有 ${total} 个友链`,
        text: total ? '这个数字包含当前友链管理列表中的全部记录。' : '目前还没有添加友链。',
      });
      return;
    }

    const todayFiles = await getTodayFiles();
    const names = todayFiles.slice(0, 3).map(file => file.original_name || file.filename).filter(Boolean);
    addMessage({
      role: 'agent',
      title: `今天新增 ${todayFiles.length} 个文件`,
      text: names.length
        ? `最近新增：${names.join('、')}${todayFiles.length > names.length ? ' 等' : ''}。`
        : '今天暂时没有新增文件。',
    });
  } catch {
    addMessage({
      role: 'agent',
      title: '暂时无法读取数据',
      text: '查询没有修改任何内容。请确认服务正常后再试。',
    });
  }
}

async function getTodayFiles() {
  const start = new Date();
  start.setHours(0, 0, 0, 0);
  const files: FileInfo[] = [];
  let page = 1;

  // 文件列表按上传时间倒序。读到今天以前即可停止，避免无意义地遍历历史文件。
  while (true) {
    const data = await getFileList({ page, page_size: 100 });
    const list = data.list || [];
    for (const file of list) {
      const uploadTime = new Date(file.upload_time).getTime();
      if (!Number.isNaN(uploadTime) && uploadTime >= start.getTime()) files.push(file);
    }
    const oldest = list[list.length - 1];
    const oldestTime = oldest ? new Date(oldest.upload_time).getTime() : 0;
    if (!list.length || list.length < 100 || (!Number.isNaN(oldestTime) && oldestTime < start.getTime())) break;
    page += 1;
  }
  return files;
}

function createTodayFeedbackAction(label = '查询今日反馈投诉', detail = '我会直接汇总今天的反馈与投诉数量、状态与最近内容，不跳转页面也不修改数据。'): AgentAction {
  return {
    kind: 'execute',
    label,
    detail,
    scope: '影响范围：仅读取今天的反馈投诉数据',
    requiresConfirmation: false,
    buttonText: '查询今日数据',
    completedText: '查询完成',
    execution: 'query-feedback-today',
    autoExecute: true,
  };
}

function extractMenuTitle(prompt: string) {
  const match = prompt.match(/(?:新增|添加|创建).{0,8}菜单(?:叫|名为|名称是|：|:)?\s*[“”"']?([^，。；、\s“”"']+)/);
  if (!match?.[1]) return '';
  const title = match[1].replace(/菜单$/, '').trim();
  return title.length <= 100 ? title : title.slice(0, 100);
}

function createMenuPreparationAction(
  payload: Record<string, string>,
  label = '准备新增菜单',
  detail = '我会打开菜单管理并预填已提供的参数。不会自动保存，链接、类型和排序仍由你在表单中确认。'
): AgentAction {
  const title = payload.title?.trim() || extractMenuTitle(payload.content || '');
  const changes = Object.entries({ title, url: payload.url, menu_type: payload.menu_type || payload.type, sort: payload.sort })
    .filter(([, value]) => value?.trim())
    .map(([key, value]) => ({ label: fieldLabels[key] || key, value: value?.trim() || '' }));
  return {
    kind: 'execute',
    label,
    detail,
    scope: '影响范围：仅预填 1 个菜单表单',
    route: '/menus',
    requiresConfirmation: false,
    buttonText: '打开并预填',
    completedText: '表单已预填',
    execution: 'prepare-menu-form',
    payload: { ...payload, title },
    autoExecute: true,
    changes,
  };
}

const fieldLabels: Record<string, string> = {
  content: '内容',
  title: '标题',
  scheduled_at: '发布时间',
  category: '分类',
  tags: '标签',
  url: '链接地址',
  description: '描述',
  type: '类型',
  menu_type: '菜单类型',
  sort: '排序',
  reply: '回复内容',
  query: '筛选条件',
};

async function runAction(action: AgentAction) {
  if (action.completed || action.executing) return;

  if (action.execution === 'query-feedback-today') {
    action.executing = true;
    try {
      const summary = await getTodayFeedbackSummary();
      action.completed = true;
      const recent = summary.items.slice(0, 4);
      addMessage({
        role: 'agent',
        title: `今日反馈投诉：${summary.total} 条`,
        text: formatTodayFeedbackSummary(summary.total, summary.pending, summary.resolved, summary.closed, recent),
      });
    } catch {
      ElMessage.error('暂时无法读取今日反馈投诉数据，请稍后重试');
    } finally {
      action.executing = false;
    }
    return;
  }

  if (action.execution === 'research-web') {
    const query = action.payload?.query?.trim();
    if (!query) {
      ElMessage.error('缺少检索主题，暂时无法联网查证');
      return;
    }

    action.executing = true;
    try {
      const result = await researchAdminOperation({ query });
      action.sources = result.results;
      action.completed = true;
      remember(action.label, action.payload?.prompt || `联网查证：${query}`);

      const researchContext = result.results
        .map((item, index) => `${index + 1}. ${item.title}\n${item.snippet}\n来源：${item.url}`)
        .join('\n\n')
        .slice(0, 5600);
      const originPrompt = action.payload?.prompt || `请查证：${query}`;
      addMessage({
        role: 'agent',
        title: result.results.length ? '已完成联网查证' : '未找到可用公开资料',
        text: result.results.length
          ? '我已整理公开网页摘要与来源。接下来会结合这些资料继续理解你的目标，并给出对应配置或操作。'
          : '本次没有取得可用结果。你可以换一个更具体的名称、产品或官网地址后再试。',
      });

      if (!result.results.length) return;
      try {
        const followUp = await interpretAdminOperation({
          message: originPrompt,
          current_page: currentPageLabel.value,
          research_context: researchContext,
        });
        applyInterpretation(followUp, originPrompt);
      } catch {
        addMessage({
          role: 'agent',
          title: '资料已整理，等待下一步理解',
          text: '公开资料仍保留在上方。意图服务暂时不可用，你可以补充想要配置的目标或稍后再试。',
        });
      }
    } catch {
      ElMessage.error('暂时无法完成公网检索，请稍后重试');
    } finally {
      action.executing = false;
    }
    return;
  }

  if (action.execution === 'create-moment-draft') {
    const content = action.payload?.content?.trim();
    if (!content) {
      ElMessage.error('缺少动态内容，暂时无法创建草稿');
      return;
    }

    action.executing = true;
    try {
      await createMoment({ content: { text: content }, is_publish: false });
      action.completed = true;
      remember(action.label, `新增一条动态，内容是：${content}`);
      addMessage({
        role: 'agent',
        title: '动态草稿已创建',
        text: '内容已保存为未发布草稿，当前列表已刷新。你可以继续补充，准备好后再由你手动发布。',
      });
      window.dispatchEvent(new CustomEvent('blog-admin-agent:refresh', { detail: { route: '/moments' } }));
      ElMessage.success('已创建未发布动态草稿');
    } catch {
      ElMessage.error('创建动态草稿失败，请稍后重试');
    } finally {
      action.executing = false;
    }
    return;
  }

  if (action.execution === 'prepare-friend-form') {
    const url = action.payload?.url?.trim();
    if (!url) {
      ElMessage.error('缺少友链地址，暂时无法预填表单');
      return;
    }

    action.executing = true;
    try {
      const [metadataResult, typeResult] = await Promise.allSettled([
        fetchLinkInfo({ url }),
        getFriendTypes(),
      ]);
      const metadata = metadataResult.status === 'fulfilled' ? metadataResult.value : undefined;
      const types = typeResult.status === 'fulfilled' ? typeResult.value.list : [];
      const defaultType = types.find(item => item.is_visible) || types[0];
      const name = metadata?.title?.trim() || action.payload?.name?.trim() || new URL(url).hostname;

      const alreadyOnTarget = route.path === '/friends';
      if (!alreadyOnTarget) await router.push('/friends');
      await nextTick();
      window.dispatchEvent(new CustomEvent('blog-admin-agent:prepare-friend', {
        detail: {
          name,
          url,
          description: metadata?.description?.trim() || action.payload?.description?.trim() || '',
          avatar: metadata?.favicon || '',
          type_id: defaultType?.id ?? null,
          type_name: defaultType?.name || '',
        },
      }));
      action.completed = true;
      remember(action.label, `新增友链：${url}`);
      emit('update:modelValue', false);
      addMessage({
        role: 'agent',
        title: '友链表单已预填',
        text: defaultType
          ? `已读取站点公开信息，并暂选“${defaultType.name}”类型。请在表单中检查内容后点击确定。`
          : '已读取站点公开信息并预填表单。尚未找到可用类型，请选择类型后点击确定。',
      });
      ElMessage.success('已打开并预填友链表单');
    } catch {
      ElMessage.error('暂时无法读取站点信息，请检查链接后重试');
    } finally {
      action.executing = false;
    }
    return;
  }

  if (action.execution === 'prepare-menu-form') {
    action.executing = true;
    try {
      const alreadyOnTarget = route.path === '/menus';
      if (!alreadyOnTarget) await router.push('/menus');
      await nextTick();
      window.dispatchEvent(new CustomEvent('blog-admin-agent:prepare-menu', {
        detail: {
          title: action.payload?.title?.trim() || '',
          url: action.payload?.url?.trim() || '',
          menu_type: action.payload?.menu_type?.trim() || action.payload?.type?.trim() || '',
          sort: action.payload?.sort?.trim() || '',
        },
      }));
      action.completed = true;
      remember(action.label, `新增菜单：${action.payload?.title || ''}`);
      emit('update:modelValue', false);
      ElMessage.success('已打开并预填菜单表单');
    } catch {
      ElMessage.error('暂时无法打开菜单表单，请稍后重试');
    } finally {
      action.executing = false;
    }
    return;
  }

  if (action.kind === 'batch') {
    remember(action.label, '批量补全标签');
    addMessage({
      role: 'agent',
      title: '批量计划已保存',
      text: '计划已加入最近操作。正式执行前还需要接入文章筛选、对象清单和逐项 API 校验。',
    });
    ElMessage.success('已保存批量任务预览');
    return;
  }

  const alreadyOnTarget = !action.route || action.route === route.path;
  if (action.route && !alreadyOnTarget) await router.push(action.route);
  remember(action.label, action.label);
  if (!alreadyOnTarget) ElMessage.success(action.kind === 'navigate' ? '已跳转到对应页面' : '已打开对应管理入口');
}

function formatTodayFeedbackSummary(total: number, pending: number, resolved: number, closed: number, items: Feedback[]) {
  const statusText = `待处理 ${pending} 条，已解决 ${resolved} 条，已关闭 ${closed} 条。`;
  if (!items.length) return `今天暂时没有新的反馈或投诉。${statusText}`;
  const detail = items.map((item, index) => {
    const content = item.form_content?.description || item.form_content?.reason || '未填写详细说明';
    const type = feedbackTypeLabel(item.report_type);
    return `${index + 1}. ${type}：${content.slice(0, 54)}${content.length > 54 ? '…' : ''}`;
  }).join('；');
  return `今天共有 ${total} 条。${statusText}最近内容：${detail}`;
}

function feedbackTypeLabel(type: Feedback['report_type']) {
  const labels: Record<Feedback['report_type'], string> = {
    copyright: '版权投诉',
    inappropriate: '不当内容举报',
    summary: '摘要问题',
    suggestion: '功能建议',
  };
  return labels[type] || '反馈';
}

function normalizeURL(value: string) {
  return /^https?:\/\//i.test(value) ? value : `https://${value}`;
}

function remember(label: string, prompt: string) {
  history.value = [
    { id: createId('history'), label, prompt, time: new Date().toLocaleString('zh-CN', { hour: '2-digit', minute: '2-digit' }) },
    ...history.value.filter(item => item.prompt !== prompt),
  ].slice(0, 8);
  persistHistory();
}
</script>

<style scoped lang="scss">
.operation-agent {
  min-height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--admin-surface);
  color: var(--admin-ink);
}

.agent-topbar,
.agent-context,
.agent-composer {
  flex-shrink: 0;
}

.agent-topbar {
  min-height: 76px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--admin-border);
}

.agent-heading {
  display: flex;
  align-items: center;
  gap: 12px;

  h2 {
    margin: 0;
    font-family: var(--admin-display);
    font-size: 21px;
    line-height: 1.2;
  }

  p {
    margin: 4px 0 0;
    color: var(--admin-muted);
    font-size: 12px;
  }
}

.agent-mark {
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  color: var(--admin-primary);
  background: var(--admin-primary-soft);
  font-size: 20px;
}

.agent-context {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  background: #fbf7f0;
  border-bottom: 1px solid var(--admin-border);
  font-size: 13px;

  .context-label {
    color: var(--admin-muted);
  }

  strong {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.context-clear {
  min-height: 32px;
  border: 0;
  color: var(--admin-primary);
  background: transparent;
  font: inherit;
  cursor: pointer;
}

.agent-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 16px 20px 24px;
}

.section-title,
.message-label {
  color: var(--admin-muted);
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.04em;
}

.quick-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;

  button {
    min-height: 36px;
    padding: 7px 10px;
    border: 1px solid var(--admin-border);
    border-radius: 999px;
    color: var(--admin-ink);
    background: var(--admin-surface);
    font: inherit;
    font-size: 13px;
    cursor: pointer;
    transition: border-color 180ms ease, background-color 180ms ease;

    &:hover,
    &:focus-visible {
      border-color: var(--admin-primary);
      background: var(--admin-primary-soft);
      outline: none;
    }
  }
}

.conversation {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin: 22px 0;
}

.message {
  max-width: 96%;

  &.user {
    align-self: flex-end;

    .message-label {
      text-align: right;
    }

    .message-body {
      color: #fff;
      background: var(--admin-primary);
    }
  }
}

.message-body {
  margin-top: 6px;
  padding: 12px 14px;
  border: 1px solid var(--admin-border);
  border-radius: 10px;
  background: #fbf7f0;
  line-height: 1.6;

  strong {
    display: block;
    font-size: 14px;
  }

  p {
    margin: 4px 0 0;
    font-size: 13px;
  }
}

.action-card {
  margin-top: 12px;
  padding: 12px;
  border: 1px solid rgb(182 90 58 / 35%);
  border-radius: 8px;
  background: var(--admin-surface);
  color: var(--admin-ink);
}

.action-card-heading,
.action-card-footer,
.change-list > div,
.history-item,
.template-list button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.action-card-heading {
  font-size: 13px;
  font-weight: 700;
}

.action-card > p {
  margin: 8px 0;
  color: var(--admin-muted);
}

.change-list {
  padding: 8px 0;
  border-top: 1px dashed var(--admin-border);
  border-bottom: 1px dashed var(--admin-border);
  font-size: 12px;

  > div + div {
    margin-top: 6px;
  }

  span { color: var(--admin-muted); }
  strong { font-size: 12px; text-align: right; }
}

.action-card-footer {
  margin-top: 10px;
  color: var(--admin-muted);
  font-size: 12px;
}

.research-sources {
  display: grid;
  gap: 8px;
  margin-top: 10px;
  padding: 10px 0;
  border-top: 1px dashed var(--admin-border);
}

.research-sources-title {
  color: var(--admin-muted);
  font-size: 12px;
  font-weight: 650;
}

.research-sources a {
  display: grid;
  gap: 2px;
  color: var(--admin-primary);
  text-decoration: none;

  &:hover strong,
  &:focus-visible strong {
    text-decoration: underline;
  }

  strong {
    overflow: hidden;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    color: var(--admin-muted);
    font-size: 12px;
    line-height: 1.45;
  }
}

.tool-section + .tool-section {
  margin-top: 20px;
}

.template-list,
.history-list {
  display: grid;
  gap: 8px;
  margin-top: 10px;
}

.template-list button {
  width: 100%;
  min-height: 58px;
  justify-content: flex-start;
  padding: 10px 12px;
  border: 1px solid var(--admin-border);
  border-radius: 8px;
  background: var(--admin-surface);
  color: var(--admin-ink);
  text-align: left;
  font: inherit;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    border-color: var(--admin-primary);
    background: var(--admin-primary-soft);
    outline: none;
  }

  > i {
    width: 28px;
    color: var(--admin-primary);
    font-size: 18px;
  }

  span { display: grid; gap: 2px; }
  strong { font-size: 13px; }
  small { color: var(--admin-muted); font-size: 12px; }
}

.history-item {
  padding: 9px 0;
  border-bottom: 1px solid var(--admin-border);

  div { display: grid; gap: 3px; }
  strong { font-size: 13px; }
  small { color: var(--admin-muted); font-size: 12px; }
}

.agent-composer {
  padding: 14px 20px 18px;
  border-top: 1px solid var(--admin-border);
  background: var(--admin-surface);
}

.composer-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 10px;

  span { color: var(--admin-muted); font-size: 12px; }
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

@media (max-width: 600px) {
  .agent-topbar,
  .agent-context,
  .agent-scroll,
  .agent-composer {
    padding-left: 16px;
    padding-right: 16px;
  }

  .agent-scroll { padding-top: 14px; }
  .message { max-width: 100%; }
  .action-card-footer { align-items: flex-start; flex-direction: column; }
}
</style>

<style lang="scss">
.operation-agent-drawer {
  max-width: 100vw;

  .el-drawer__body {
    height: 100%;
    padding: 0;
  }
}

@media (max-width: 600px) {
  .operation-agent-drawer {
    width: 100% !important;
  }
}
</style>
