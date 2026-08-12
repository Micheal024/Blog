<template>
  <div class="sidebar" :class="{ 'is-collapse': isCollapse }">
    <div class="logo">
      <span v-show="!isCollapse">博客管理系统</span>
    </div>
    <el-menu
      :default-active="route.path"
      :collapse="isCollapse"
      background-color="transparent"
      text-color="#c8c0b6"
      active-text-color="#ffffff"
      router
      @select="handleMenuSelect"
    >
      <el-menu-item index="/">
        <i class="ri-dashboard-2-line ri-lg"></i>
        <template #title><span>仪表盘</span></template>
      </el-menu-item>

      <el-sub-menu index="content">
        <template #title>
          <i class="ri-layout-2-line ri-lg"></i>
          <span>内容管理</span>
        </template>
        <el-menu-item index="/articles">
          <i class="ri-article-line ri-lg"></i>
          <template #title>文章管理</template>
        </el-menu-item>
        <el-menu-item index="/moments">
          <i class="ri-chat-3-line ri-lg"></i>
          <template #title>动态管理</template>
        </el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="interaction">
        <template #title>
          <i class="ri-chat-2-line ri-lg"></i>
          <span>互动管理</span>
        </template>
        <el-menu-item index="/friends">
          <i class="ri-links-line ri-lg"></i>
          <template #title>友链管理</template>
        </el-menu-item>
        <el-menu-item index="/comments">
          <i class="ri-message-3-line ri-lg"></i>
          <template #title>评论管理</template>
        </el-menu-item>
        <el-menu-item index="/rssfeed">
          <i class="ri-rss-line ri-lg"></i>
          <template #title>RSS订阅</template>
        </el-menu-item>
        <el-menu-item index="/feedback">
          <i class="ri-feedback-line ri-lg"></i>
          <template #title>反馈投诉</template>
        </el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="management">
        <template #title>
          <i class="ri-admin-line ri-lg"></i>
          <span>系统管理</span>
        </template>
        <el-menu-item index="/users">
          <i class="ri-team-line ri-lg"></i>
          <template #title>用户管理</template>
        </el-menu-item>
        <el-menu-item index="/files">
          <i class="ri-folder-image-line ri-lg"></i>
          <template #title>文件管理</template>
        </el-menu-item>
        <el-menu-item index="/menus">
          <i class="ri-menu-line ri-lg"></i>
          <template #title>菜单管理</template>
        </el-menu-item>
        <el-menu-item index="/visits">
          <i class="ri-file-list-3-line ri-lg"></i>
          <template #title>访问日志</template>
        </el-menu-item>
        <el-menu-item index="/systems">
          <i class="ri-information-line ri-lg"></i>
          <template #title>系统信息</template>
        </el-menu-item>
        <el-menu-item index="/settings">
          <i class="ri-settings-3-line ri-lg"></i>
          <template #title>系统设置</template>
        </el-menu-item>
      </el-sub-menu>
    </el-menu>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router';

const route = useRoute();

defineProps<{
  isCollapse: boolean;
}>();

const emit = defineEmits(['menu-click']);

// 菜单选择事件处理
const handleMenuSelect = () => {
  emit('menu-click');
};
</script>

<style scoped lang="scss">
.sidebar {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;

  .logo {
    height: 68px;
    padding: 12px 18px;
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-bottom: 1px solid rgb(255 255 255 / 12%);

    span {
      color: #fff;
      font-size: 15px;
      font-weight: 700;
      letter-spacing: 0.02em;
    }
  }

  &.is-collapse {
    .logo {
      padding: 10px;

      span {
        display: none;
      }
    }
  }

  :deep(.el-menu) {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    scrollbar-gutter: stable;
    scrollbar-color: rgb(255 255 255 / 34%) transparent;
    scrollbar-width: thin;
    border-right: none;
    background: transparent;
    padding: 8px 10px;

    &::-webkit-scrollbar {
      width: 7px;
    }

    &::-webkit-scrollbar-track {
      margin: 8px 0;
      background: transparent;
    }

    &::-webkit-scrollbar-thumb {
      min-height: 42px;
      border: 2px solid transparent;
      border-radius: 999px;
      background: rgb(255 255 255 / 28%);
      background-clip: padding-box;
    }

    &:hover::-webkit-scrollbar-thumb {
      background-color: rgb(255 255 255 / 46%);
    }

    .el-menu-item,
    .el-sub-menu__title {
      position: relative;
      height: 46px;
      margin: 3px 0;
      border-radius: 8px;
      font-size: 14px;
      font-weight: 500;
      transition: background-color 180ms ease, color 180ms ease;

      i {
        width: 22px;
        margin-right: 10px;
        color: var(--admin-sidebar-muted);
        transition: color 180ms ease;
      }

      &:hover {
        background: rgb(255 255 255 / 8%);
        color: #fff;
      }

      &.is-active {
        background: linear-gradient(90deg, rgb(182 90 58 / 96%), rgb(157 70 45 / 90%));
        color: #fff;
        box-shadow: 0 6px 14px rgb(182 90 58 / 24%);

        i { color: #fff; }
      }
    }

    .el-sub-menu__title {
      color: var(--admin-sidebar-muted);
    }

    .el-menu {
      background: rgb(0 0 0 / 10%);
      border-radius: 8px;
      padding: 4px;

      .el-menu-item {
        height: 42px;
        margin: 2px 0;
        padding-left: 34px !important;
      }
    }
  }
}
</style>
