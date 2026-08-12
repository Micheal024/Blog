<script lang="ts" setup>
const { blogConfig } = useSysConfig();
const displayText = ref('');
const typingSpeed = 150; // 打字速度（毫秒）
const deletingSpeed = 80; // 删除速度（毫秒）
const pauseTime = 2000; // 暂停时间（毫秒）
let typingTimer: number | null = null;
let startupTimer: number | null = null;

// 获取打字机文本列表
const getTypingTexts = (): string[] => {
  try {
    const parsed = JSON.parse(blogConfig.value.typing_texts || '[]');
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
};

const scrollToContent = () => {
  document.querySelector<HTMLElement>('#main-content')?.scrollIntoView({ behavior: 'smooth' });
};

const typeWriter = () => {
  const texts = getTypingTexts();
  if (texts.length === 0) return;

  let textIndex = 0; // 当前显示的文本索引
  let charIndex = 0; // 当前字符索引
  let isDeleting = false;

  const animate = () => {
    const currentText = texts[textIndex];
    if (!currentText) return;

    if (!isDeleting) {
      // 打字阶段
      if (charIndex < currentText.length) {
        displayText.value += currentText.charAt(charIndex);
        charIndex++;
        typingTimer = window.setTimeout(animate, typingSpeed);
      } else {
        // 打完后停留一会再删除
        isDeleting = true;
        typingTimer = window.setTimeout(animate, pauseTime);
      }
    } else {
      // 删除阶段
      if (charIndex > 0) {
        displayText.value = currentText.substring(0, charIndex - 1);
        charIndex--;
        typingTimer = window.setTimeout(animate, deletingSpeed);
      } else {
        // 删除完成，切换到下一条文本
        isDeleting = false;
        textIndex = (textIndex + 1) % texts.length; // 循环到下一条
        typingTimer = window.setTimeout(animate, typingSpeed);
      }
    }
  };

  animate();
};

onMounted(() => {
  const texts = getTypingTexts();
  const prefersReducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const isTouchDevice = window.matchMedia('(pointer: coarse)').matches;

  // 移动端使用静态副标题，避免持续定时器和频繁文本重排影响滚动流畅度。
  if (prefersReducedMotion || isTouchDevice) {
    displayText.value = texts[0] || blogConfig.value.subtitle || '';
    return;
  }

  // 延迟一点开始打字效果
  startupTimer = window.setTimeout(typeWriter, 500);
});

onUnmounted(() => {
  if (startupTimer) {
    clearTimeout(startupTimer);
  }
  if (typingTimer) {
    clearTimeout(typingTimer);
  }
});
</script>

<template>
  <header class="home-header">
    <div class="site-info">
      <p class="site-kicker">个人博客 · 技术与生活</p>
      <h1>{{ blogConfig.title }}</h1>
      <div class="site-subtitle">
        <span id="subtitle">{{ displayText }}</span>
        <span class="cursor">|</span>
      </div>
    </div>
    <button class="scroll-indicator" type="button" aria-label="开始阅读" @click="scrollToContent">
      <i class="ri-arrow-down-s-line ri-2x"></i>
    </button>
  </header>
</template>

<style lang="scss" scoped>
.home-header {
  position: relative;
  min-height: calc(100svh - var(--flec-navbar-height));
  height: calc(100vh - var(--flec-navbar-height));
  width: 100%;

  // 复用深色模式的背景暗度，但只作用于首页首屏。
  &::before {
    position: absolute;
    inset: 0;
    background: var(--flec-home-hero-scrim);
    content: '';
  }

  .site-info {
    position: absolute;
    // 让标题落在天空与街景的交界处，避免视觉重心被水面拉低。
    top: 37%;
    z-index: 1;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-direction: column;

    h1 {
      font-size: clamp(2.2rem, 3.8vw, 3.5rem);
      color: #fff;
      text-align: center;
      letter-spacing: 0.01em;
    }

    .site-kicker {
      margin-bottom: 10px;
      color: rgba(255, 255, 255, 0.9);
      font-size: 0.85rem;
      letter-spacing: 0.12em;
    }

    .site-subtitle {
      margin-top: 8px;
      font-size: clamp(1.1rem, 2.6vw, 1.55rem);
      color: rgba(255, 255, 255, 0.96);
      text-align: center;

      .cursor {
        display: inline-block;
        margin-left: 4px;
        animation: blink 1s infinite;
      }
    }
  }

  .scroll-indicator {
    position: absolute;
    bottom: 10px;
    left: 50%;
    width: auto;
    min-height: 48px;
    padding: 0 16px;
    border: 1px solid rgba(255, 255, 255, 0.5);
    border-radius: 999px;
    color: #fff;
    transform: translateX(-50%);
    background: rgba(13, 28, 38, 0.2);
    backdrop-filter: blur(8px);
    animation: bounce 1.5s infinite;
    cursor: pointer;
    touch-action: manipulation;

    i {
      color: #eee;
      position: relative;
      text-align: center;
    }
  }
}

@keyframes bounce {
  0% {
    opacity: 0.4;
    transform: translate(-50%, 0);
  }

  50% {
    opacity: 1;
    transform: translate(-50%, -8px);
  }

  100% {
    opacity: 0.4;
    transform: translate(-50%, 0);
  }
}

@keyframes blink {
  0%,
  49% {
    opacity: 1;
  }

  50%,
  100% {
    opacity: 0;
  }
}

// 响应式设计
@media screen and (max-width: 768px) {
  .home-header {
    height: min(72svh, 560px);
    min-height: min(72svh, 560px);

    .site-info {
      top: 39%;

      h1 {
        font-size: clamp(2rem, 9vw, 2.5rem);
      }

      .site-subtitle {
        font-size: clamp(1.1rem, 5vw, 1.4rem);
      }
    }

    .scroll-indicator {
      animation: none;
      bottom: max(18px, env(safe-area-inset-bottom));
    }
  }
}
</style>
