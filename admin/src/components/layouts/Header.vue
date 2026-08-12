<template>
  <div class="header">
    <div class="left">
      <!-- 移动端：label 触发 checkbox -->
      <label for="sidebar-toggle" class="toggle-sidebar mobile-only">
        <i class="ri-menu-line ri-lg"></i>
      </label>
      <!-- 桌面端：折叠按钮 -->
      <div class="toggle-sidebar desktop-only" @click="handleToggleSidebar">
        <i class="ri-menu-fold-3-line ri-lg" v-if="!sidebarCollapsed"></i>
        <i class="ri-menu-unfold-3-line ri-lg" v-else></i>
      </div>
    </div>
    <div class="right">
      <el-tooltip content="打开工作助手" placement="bottom">
        <el-button class="operation-agent-trigger" circle text aria-label="打开工作助手" @click="emit('open-agent')">
          <i class="ri-sparkling-2-line ri-lg"></i>
        </el-button>
      </el-tooltip>
      <NotificationBell />
      <el-dropdown trigger="click">
        <span class="user-info">
          <el-avatar :src="userAvatar" />
          <span class="nickname hide-on-mobile">{{ nickname }}</span>
          <el-icon class="arrow-icon"><ArrowDown /></el-icon>
        </span>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item disabled>
              <el-icon><User /></el-icon>
              <span>{{ nickname }}</span>
            </el-dropdown-item>
            <el-dropdown-item divided @click="handleLogout">
              <el-icon><SwitchButton /></el-icon>
              <span>退出登录</span>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { User, SwitchButton, ArrowDown } from '@element-plus/icons-vue';
import NotificationBell from '@/components/common/NotificationBell.vue';
import { logout as logoutApi } from '@/api/user';
import { clearAuthState, getUserInfo } from '@/utils/auth';

const router = useRouter();
const DEFAULT_AVATAR = 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png';
const nickname = computed(() => getUserInfo()?.nickname || 'Admin');
const userAvatar = computed(() => getUserInfo()?.avatar || DEFAULT_AVATAR);

// 接收 props
interface Props {
  layoutMode: 'drawer' | 'fixed';
  sidebarCollapsed: boolean;
}

defineProps<Props>();

// 定义事件
const emit = defineEmits(['toggle-sidebar', 'open-agent']);

const handleToggleSidebar = () => {
  emit('toggle-sidebar');
};

const handleLogout = async () => {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
      type: 'warning',
      confirmButtonText: '确定',
      cancelButtonText: '取消',
    });

    try {
      await logoutApi();
    } catch (error) {
      console.error('登出 API 调用失败:', error);
    }

    clearAuthState();
    ElMessage.success('已退出登录');
    router.push('/login');
  } catch {}
};
</script>

<style scoped lang="scss">
.header {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;

  // 移动端减小内边距
  @media (max-width: 767px) {
    padding: 0 12px;
  }

  .left {
    display: flex;
    align-items: center;

    .toggle-sidebar {
      width: 44px;
      height: 44px;
      margin-right: 16px;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      font-size: 20px;
      cursor: pointer;
      border-radius: 10px;
      color: #475467;
      transition: background-color 180ms ease, color 180ms ease, transform 180ms ease;

      &:hover {
        background-color: var(--admin-primary-soft);
        color: var(--admin-primary);
        transform: translateY(-1px);
      }

      // 移动端增大触摸区域
      @media (max-width: 767px) {
        margin-right: 8px;
      }
    }

    // 移动端显示/隐藏
    .mobile-only {
      display: none;
      @media (max-width: 768px) {
        display: block;
      }
    }

    .desktop-only {
      display: block;
      @media (max-width: 768px) {
        display: none;
      }
    }
  }

    .right {
      display: flex;
      align-items: center;
      gap: 8px;

    .operation-agent-trigger {
      width: 44px;
      height: 44px;
      padding: 0;
      color: var(--admin-primary);
      border: 1px solid var(--admin-border);
      background: var(--admin-surface);

      &:hover,
      &:focus-visible {
        color: var(--admin-primary-hover);
        border-color: var(--admin-primary);
        background: var(--admin-primary-soft);
      }
    }

    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      cursor: pointer;
      min-height: 48px;
      padding: 4px 10px;
      border-radius: 10px;
      transition: background-color 180ms ease, box-shadow 180ms ease;
      outline: none;

      &:hover {
        background-color: #fbf7f0;
      }

      &:focus {
        outline: 2px solid rgb(182 90 58 / 34%);
        outline-offset: 2px;
      }

      .nickname {
        font-size: 14px;
        color: var(--admin-ink);
        font-weight: 600;
      }

      .arrow-icon {
        font-size: 12px;
        color: #909399;
      }
    }
  }
}

.hide-on-mobile {
  @media (max-width: 768px) {
    display: none !important;
  }
}
</style>
