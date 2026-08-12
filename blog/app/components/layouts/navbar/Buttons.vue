<script setup lang="ts">
interface Emits {
  (e: 'toggleDrawer'): void;
}

const emit = defineEmits<Emits>();

// 搜索相关状态
const showSearchModal = ref(false);

// 打开搜索弹窗
const openSearch = () => {
  showSearchModal.value = true;
};

</script>

<template>
  <div class="nav-button">
    <button class="brighten" @click="openSearch" aria-label="搜索">
      <i class="ri-search-line ri-xl"></i>
    </button>
    <!-- 主题切换按钮 - 使用 CSS 控制图标显示，避免 SSR 闪烁 -->
    <button class="brighten theme-toggle" @click="toggleTheme" aria-label="切换主题">
      <i class="ri-moon-line ri-xl theme-icon-moon"></i>
      <i class="ri-sun-line ri-xl theme-icon-sun"></i>
    </button>
    <button class="button-menu brighten" @click="emit('toggleDrawer')" aria-label="打开菜单">
      <i class="ri-menu-line ri-xl"></i>
    </button>
  </div>

  <!-- 搜索弹窗 -->
  <FeaturesModalsSearchModal v-model="showSearchModal" />
</template>

<style lang="scss" scoped>
.nav-button {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;

  .button-menu {
    display: none;
  }

  button {
    width: 44px;
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 12px;
    touch-action: manipulation;
    transition: color 180ms ease, background-color 180ms ease, transform 180ms ease;

    &:active {
      transform: scale(0.94);
    }
  }

  // 主题切换按钮图标控制
  .theme-toggle {
    position: relative;
    width: 44px;
    height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;

    .theme-icon-moon,
    .theme-icon-sun {
      position: absolute;
      transition: opacity 0.2s ease;
    }
  }

}

@media screen and (max-width: 900px) {
  .button-menu {
    display: inline-flex !important;
  }
}
</style>
