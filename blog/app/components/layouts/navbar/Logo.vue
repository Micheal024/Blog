<script setup lang="ts">
const { blogConfig } = useSysConfig();
</script>

<template>
  <div class="logo-container">
    <a href="/" class="logo brighten" aria-label="返回首页">
      <span>{{ blogConfig.title }}</span>
    </a>
  </div>
</template>

<style lang="scss" scoped>
.logo-container {
  .logo {
    display: inline-flex;
    min-height: 44px;
    align-items: center;
    font-size: 1.1rem;
    font-weight: 600;
  }

}
</style>
