<script setup lang="ts">
interface Props {
  isScrollingDown: boolean;
  isFixed: boolean;
}

defineProps<Props>();

const { flatNavigationMenus } = useMenus();
const { blogConfig } = useSysConfig();
const { currentArticle } = useCurrentArticle();

const scrollToTop = () => {
  window.scrollTo({ top: 0, behavior: 'smooth' });
};

const displayTitle = computed(() => {
  return currentArticle.value?.title || blogConfig.value.title;
});

// 保留阅读相关入口在一级导航，将互动类入口收进“更多”，降低首屏信息密度。
const primaryTitles = new Set(['归档', '分类', '标签', '关于']);
const primaryMenus = computed(() =>
  flatNavigationMenus.value.filter(menu => primaryTitles.has(menu.title))
);
const secondaryMenus = computed(() =>
  flatNavigationMenus.value.filter(menu => !primaryTitles.has(menu.title))
);
</script>

<template>
  <div class="nav-menu">
    <div class="menu-items" :class="{ hide: isScrollingDown && isFixed }">
      <template v-for="menu in primaryMenus" :key="menu.id">
        <!-- 有子菜单的菜单项 -->
        <div v-if="menu.children && menu.children.length > 0" class="menu-item dropdown">
          <a v-if="menu.url" :href="menu.url" class="brighten" :aria-label="menu.title">
            <i v-if="menu.icon" :class="menu.icon"></i>
            <span>{{ menu.title }}</span>
            <i class="ri-arrow-down-s-line arrow-icon"></i>
          </a>

          <span v-else class="brighten menu-label">
            <i v-if="menu.icon" :class="menu.icon"></i>
            <span>{{ menu.title }}</span>
            <i class="ri-arrow-down-s-line arrow-icon"></i>
          </span>

          <!-- 下拉菜单 -->
          <ul class="dropdown-menu">
            <li v-for="child in menu.children" :key="child.id">
              <a :href="child.url" :aria-label="child.title">
                <i v-if="child.icon" :class="child.icon"></i>
                <span>{{ child.title }}</span>
              </a>
            </li>
          </ul>
        </div>

        <!-- 无子菜单的菜单项 -->
        <a v-else :href="menu.url" class="brighten" :aria-label="menu.title">
          <i v-if="menu.icon" :class="menu.icon"></i>
          <span>{{ menu.title }}</span>
        </a>
      </template>

      <div v-if="secondaryMenus.length" class="menu-item dropdown more-menu">
        <button class="brighten menu-label" type="button" aria-label="打开更多导航">
          <span>更多</span>
          <i class="ri-arrow-down-s-line arrow-icon"></i>
        </button>
        <ul class="dropdown-menu">
          <li v-for="menu in secondaryMenus" :key="menu.id">
            <a :href="menu.url" :aria-label="menu.title">
              <i v-if="menu.icon" :class="menu.icon"></i>
              <span>{{ menu.title }}</span>
            </a>
          </li>
        </ul>
      </div>

    </div>
    <div class="scroll-title" :class="{ show: isScrollingDown && isFixed }">
      <a
        href="#"
        class="scroll-to-top brighten no-after"
        @click.prevent="scrollToTop"
        aria-label="回到顶部"
      >
        <span class="title" aria-hidden="true">{{ displayTitle }}</span>
      </a>
    </div>
  </div>
</template>

<style lang="scss" scoped>
@use '@/assets/css/mixins' as *;

.nav-menu {
  flex: 3;
  display: flex;
  justify-content: center;
  gap: 2rem;
  position: relative;

  .menu-items {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    opacity: 1;
    transform: translateY(0);
    transition: all 0.3s ease;

    &.hide {
      opacity: 0;
      transform: translateY(-20px);
      pointer-events: none;
    }

    a,
    .menu-label {
      min-height: 44px;
      margin: 0 0.25rem;
      display: flex;
      align-items: center;
      gap: 0.3rem;
      white-space: nowrap;
      cursor: pointer;

      i {
        font-size: 1rem;
      }

      .arrow-icon {
        font-size: 1.1rem;
        transition: transform 0.3s ease;
      }
    }

    // 下拉菜单容器
    .menu-item.dropdown {
      position: relative;

      &:hover,
      &:focus-within {
        .dropdown-menu {
          visibility: visible;
          opacity: 1;
          transform: translateX(-50%) translateY(0);
          pointer-events: auto;

          li {
            opacity: 1;
            transform: translateY(0);
          }
        }

        .arrow-icon {
          transform: rotate(180deg);
        }
      }

      .dropdown-menu {
        @extend .cardHover;
        visibility: hidden;
        backdrop-filter: blur(30px);
        position: absolute;
        left: 50%;
        margin-top: 15px;
        padding: 8px;
        min-width: 168px;
        opacity: 0;
        transform: translateX(-50%) translateY(-10px);
        transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
        pointer-events: none;

        &::before {
          position: absolute;
          top: -20px;
          left: 50%;
          width: 80%;
          height: 30px;
          content: '';
          transform: translateX(-50%);
        }

        li {
          display: block;
          width: 100%;
          list-style: none;
          white-space: nowrap;
          opacity: 0;
          transform: translateY(-5px);
          transition: all 0.2s ease;

          @for $i from 1 through 10 {
            &:nth-child(#{$i}) {
              transition-delay: #{$i * 0.03}s;
            }
          }

          a {
            display: flex;
            align-items: center;
            min-height: 44px;
            padding: 10px 14px;
            margin: 0;
            width: 100%;
            color: var(--flec-nav-fixed-font);
            text-shadow: none !important;
            transition: all 0.2s ease;

            &:hover {
              color: var(--flec-nav-fixed-font-hover);
              background: var(--flec-nav-menu-bg-hover);
              border-radius: 12px;
            }

            i {
              margin-right: 6px;
            }
          }
        }
      }

      &.more-menu .dropdown-menu {
        right: 0;
        left: auto;
        transform: translateY(-10px);
      }

      &.more-menu:hover .dropdown-menu,
      &.more-menu:focus-within .dropdown-menu {
        transform: translateY(0);
      }
    }
  }

  .scroll-title {
    width: 100%;
    position: absolute;
    opacity: 0;
    pointer-events: none;
    transform: translateY(20px);
    transition: all 0.3s ease;

    &.show {
      opacity: 1;
      pointer-events: auto;
      transform: translateY(0);
    }

    .scroll-to-top {
      display: flex;
      justify-content: center;
      width: 100%;
      text-align: center;

      .title {
        display: inline;
      }

      .top {
        display: none;
      }
    }
  }
}

@media screen and (max-width: 900px) {
  .nav-menu {
    display: none;
  }
}

@media screen and (min-width: 901px) and (max-width: 1180px) {
  .nav-menu .menu-items {
    gap: 0;

    a,
    .menu-label {
      margin: 0 0.125rem;
      font-size: 0.92rem;
    }
  }
}
</style>
