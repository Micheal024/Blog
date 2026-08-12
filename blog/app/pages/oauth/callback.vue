<script setup lang="ts">
// OAuth 登录已从博客前台移除，旧回调地址统一返回首页。
await navigateTo('/', { redirectCode: 301 });
</script>

<template>
  <div></div>
</template>
