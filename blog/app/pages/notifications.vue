<script setup lang="ts">
// 通知中心依赖账号登录，博客前台已改为游客访问模式。
await navigateTo('/', { redirectCode: 301 });
</script>

<template>
  <div></div>
</template>
