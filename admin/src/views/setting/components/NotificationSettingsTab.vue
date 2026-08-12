<template>
  <el-form :model="form" label-width="120px" class="setting-form">
    <el-divider content-position="left">邮件通知配置</el-divider>

    <el-form-item label="邮箱服务器">
      <el-input v-model="form.email_host" placeholder="例如 smtp.163.com" :disabled="loading" />
    </el-form-item>

    <el-form-item label="邮箱端口">
      <el-input
        v-model="form.email_port"
        type="number"
        placeholder="例如 465"
        :disabled="loading"
      />
    </el-form-item>

    <el-form-item label="邮箱用户名">
      <el-input
        v-model="form.email_username"
        placeholder="邮箱账号，例如 user@domain.com"
        :disabled="loading"
      />
    </el-form-item>

    <el-form-item label="邮箱密码">
      <el-input
        v-model="form.email_password"
        type="password"
        show-password
        placeholder="邮箱授权码或密码"
        :disabled="loading"
        autocomplete="new-password"
      />
    </el-form-item>

  <section id="feishu-notification" class="feishu-notification-guide" tabindex="-1">
    <el-divider content-position="left">飞书通知配置</el-divider>
    <el-alert type="info" :closable="false" show-icon>
      <template #title>这组配置用于把评论、友链申请和反馈等管理通知发送到指定飞书群。</template>
    </el-alert>

    <div class="guide-card" :class="{ 'is-expanded': guideExpanded }">
      <button
        type="button"
        class="guide-trigger"
        :aria-expanded="guideExpanded"
        aria-controls="feishu-guide-content"
        @click="guideExpanded = !guideExpanded"
      >
        <span>
          <span class="guide-kicker">准备清单</span>
          <strong>只需要准备 3 项</strong>
        </span>
        <span class="guide-trigger-hint">
          {{ guideExpanded ? '收起说明' : '展开查看' }}
          <i :class="guideExpanded ? 'ri-arrow-up-s-line' : 'ri-arrow-down-s-line'" aria-hidden="true"></i>
        </span>
      </button>
      <div v-show="guideExpanded" id="feishu-guide-content" class="guide-content">
        <ol>
          <li>在飞书开放平台创建企业自建应用，并记录 <strong>App ID</strong> 与 <strong>App Secret</strong>。</li>
          <li>为应用添加机器人能力，把机器人加入接收通知的群聊。</li>
          <li>从目标群聊获取 <strong>群聊 ID</strong>，填入下方后点击本页“保存配置”。</li>
        </ol>
        <div class="guide-links">
          <el-link href="https://open.feishu.cn/document/develop-an-echo-bot/faq?lang=zh-CN" target="_blank" type="primary">创建并配置飞书应用</el-link>
          <el-link href="https://open.feishu.cn/document/server-docs/event-subscription-guide/overview?lang=zh-CN" target="_blank" type="primary">配置事件订阅（可选）</el-link>
        </div>
        <p class="guide-note">本项目使用飞书长连接接收交互事件，不需要填写公网回调地址。请勿把 App Secret 发到聊天记录或提交到代码仓库。</p>
      </div>
    </div>
  </section>

    <el-form-item label="App ID">
      <el-input v-model="form.feishu_app_id" placeholder="飞书应用ID" :disabled="loading" />
    </el-form-item>

    <el-form-item label="App Secret">
      <el-input
        v-model="form.feishu_secret"
        type="password"
        show-password
        placeholder="飞书应用Secret"
        :disabled="loading"
        autocomplete="new-password"
      />
    </el-form-item>

    <el-form-item label="群聊 ID">
      <el-input v-model="form.feishu_chat_id" placeholder="接收通知的群聊ID" :disabled="loading" />
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { ref } from 'vue';

export interface NotificationForm {
  email_host: string;
  email_port: string;
  email_username: string;
  email_password: string;
  feishu_app_id: string;
  feishu_secret: string;
  feishu_chat_id: string;
}

const form = defineModel<NotificationForm>('form', { required: true });
const guideExpanded = ref(false);

defineProps<{
  loading?: boolean;
}>();
</script>

<style lang="scss" scoped>
.feishu-notification-guide {
  scroll-margin-top: 24px;
  outline: none;
}

.guide-card {
  margin: 0 0 22px 120px;
  border: 1px solid var(--el-color-primary-light-7);
  border-radius: 10px;
  background: var(--el-color-primary-light-9);

  &.is-expanded {
    box-shadow: 0 8px 22px rgb(73 111 148 / 8%);
  }

  h3 {
    margin: 3px 0 10px;
    font-size: 16px;
  }
}

.guide-trigger {
  width: 100%;
  min-height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 18px;
  border: 0;
  border-radius: 10px;
  color: var(--el-text-color-primary);
  background: transparent;
  text-align: left;
  font: inherit;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    background: rgb(255 255 255 / 55%);
    outline: none;
  }

  > span:first-child {
    display: grid;
    gap: 3px;

    strong { font-size: 16px; }
  }
}

.guide-trigger-hint {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  color: var(--el-color-primary);
  font-size: 13px;
  font-weight: 600;

  i { font-size: 18px; }
}

.guide-content {
  padding: 0 18px 16px;

  ol {
    margin: 0;
    padding-left: 20px;
    color: var(--el-text-color-regular);
    line-height: 1.75;
  }
}

.guide-kicker {
  color: var(--el-color-primary);
  font-size: 12px;
  font-weight: 700;
}

.guide-links {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 20px;
  margin-top: 12px;
}

.guide-note {
  margin: 12px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.6;
}

// 移动端适配
@media (max-width: 768px) {
  .guide-card {
    margin-left: 0;
  }

  .guide-trigger {
    padding: 13px 14px;
  }

  .guide-content {
    padding: 0 14px 14px;
  }

  :deep(.el-form-item__label) {
    width: 100px !important;
    font-size: 13px;
  }
}
</style>
