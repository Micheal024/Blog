<script setup lang="ts">
import { getArticlesForWeb } from '@/composables/api/article';

definePageMeta({
  typeHeader: 'home',
});

const { articles, total, currentPage, pageSize, fetchArticles } = useArticles();
const { blogConfig } = useSysConfig();

const homeLayout = computed(() => blogConfig.value['home_layout'] || 'waterfall');

const { waterfall } = useWaterfall({
  containerSelector: '#post-list',
  columns: 2,
  gap: 16,
  waitForImages: false,
  debounceDelay: 50,
});

// 使用SSR获取首页数据
const { data: initialData } = await useAsyncData('articles-list', async () => {
  const { list, total: resTotal } = await getArticlesForWeb({
    page: 1,
    page_size: 20,
  });
  return { list, total: resTotal };
});

// 初始化数据
if (initialData.value) {
  articles.value = (initialData.value.list || []).slice(0, 10);
  total.value = initialData.value.total || 0;
  currentPage.value = 1;
}

const handlePageChange = async (page: number) => {
  await fetchArticles({ page });
  if (process.client) {
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }
  setTimeout(() => waterfall(), 100);
};

onMounted(async () => {
  // 只在客户端初始化瀑布流（仅针对瀑布流布局）
  if (process.client && homeLayout.value === 'waterfall') {
    await nextTick();
    requestAnimationFrame(() => {
      waterfall();
    });
  }
});

// 监听路由变化，处理从详情页返回的情况
const route = useRoute();
watch(
  () => route.path,
  async newPath => {
    if (newPath === '/' && process.client && homeLayout.value === 'waterfall') {
      await nextTick();
      setTimeout(() => {
        waterfall();
      }, 50);
    }
  }
);

watch(
  () => articles.value.length,
  () => {
    if (homeLayout.value === 'waterfall') {
      setTimeout(() => waterfall(), 50);
    }
  }
);

useSeoMeta({
  title: '首页',
  description: () =>
    blogConfig.value.description || '欢迎来到我的博客，分享技术、生活与思考的个人空间',
});
</script>

<template>
  <div class="home-page">
    <FeaturesMomentWidget />

    <section class="home-feed" aria-labelledby="latest-articles-title">
      <div class="home-feed-heading">
        <div>
          <p class="eyebrow">LATEST WRITING</p>
          <h2 id="latest-articles-title">最新文章</h2>
        </div>
        <NuxtLink v-if="total > 0" class="archive-link" to="/archive">
          查看全部 <i class="ri-arrow-right-line" aria-hidden="true"></i>
        </NuxtLink>
      </div>

    <!-- 瀑布流布局 -->
    <div v-if="articles.length && homeLayout === 'waterfall'" id="post-list">
      <article v-for="article in articles" :key="article.id" class="post-items">
        <div v-if="article.is_top || article.is_essence" class="post-badge">
          <span v-if="article.is_top" class="badge-top">置顶</span>
          <span v-else-if="article.is_essence" class="badge-essence">精选</span>
        </div>
        <div v-if="article.cover" class="post-cover">
          <NuxtLink :to="article.url" :aria-label="`阅读文章：${article.title}`">
            <NuxtImg :src="article.cover" :alt="article.title" loading="lazy" />
          </NuxtLink>
        </div>
        <div class="post-info">
          <NuxtLink class="article-title" :to="article.url">{{ article.title }}</NuxtLink>
          <div class="article-meta-wrap">
            <span class="article-date">
              <i class="ri-calendar-2-fill"></i>
              <span class="article-meta-label">发表于</span>
              <span>{{ formatDate(article.publish_time) }}</span>
            </span>
            <span class="article-meta" v-if="article.category">
              <i class="ri-inbox-2-fill"></i>
              <NuxtLink class="article-meta__categories" :to="article.category.url">{{
                article.category.name
              }}</NuxtLink>
            </span>
            <span class="article-meta tags" v-if="article.tags?.length">
              <template v-for="(tag, index) in article.tags" :key="tag.id">
                <template v-if="Number(index) > 0">
                  <span class="article-meta-link">•</span>
                </template>
                <i class="ri-price-tag-3-fill"></i>
                <NuxtLink class="article-meta__tags" :to="tag.url">{{ tag.name }}</NuxtLink>
              </template>
            </span>
            <span class="article-meta comments">
              <i class="ri-message-3-fill"></i>
              <span>{{ article.comment_count }}条评论</span>
            </span>
          </div>
          <div class="post-desc">
            {{ article.summary }}
          </div>
        </div>
      </article>
    </div>

    <!-- 单列布局 -->
    <div v-else-if="articles.length" class="single-column-list">
      <article v-for="article in articles" :key="article.id" class="single-column-item">
        <div class="single-column-info">
          <NuxtLink class="single-column-title" :to="article.url">{{ article.title }}</NuxtLink>
          <div class="single-column-meta">
            <span class="article-date">
              <i class="ri-calendar-2-fill"></i>
              <span>{{ formatDate(article.publish_time) }}</span>
            </span>
            <span class="article-meta" v-if="article.category">
              <i class="ri-inbox-2-fill"></i>
              <NuxtLink class="article-meta__categories" :to="article.category.url">{{
                article.category.name
              }}</NuxtLink>
            </span>
            <span class="article-meta tags" v-if="article.tags?.length">
              <template v-for="(tag, index) in article.tags" :key="tag.id">
                <template v-if="Number(index) > 0">
                  <span class="article-meta-link">•</span>
                </template>
                <i class="ri-price-tag-3-fill"></i>
                <NuxtLink class="article-meta__tags" :to="tag.url">{{ tag.name }}</NuxtLink>
              </template>
            </span>
          </div>
          <div class="single-column-desc">
            {{ article.summary }}
          </div>
        </div>
        <div class="single-column-cover" v-if="article.cover">
          <div v-if="article.is_top || article.is_essence" class="single-column-badge">
            <span v-if="article.is_top" class="badge-top">置顶</span>
            <span v-else-if="article.is_essence" class="badge-essence">精选</span>
          </div>
          <NuxtLink :to="article.url" :aria-label="`阅读文章：${article.title}`">
            <NuxtImg :src="article.cover" :alt="article.title" loading="lazy" />
          </NuxtLink>
        </div>
      </article>
    </div>

    <div v-else class="home-empty" role="status">
      <i class="ri-quill-pen-line" aria-hidden="true"></i>
      <h3>新的文章正在酝酿</h3>
      <p>先去看看最近的动态，或从分类与归档中慢慢逛起。</p>
      <div class="empty-actions">
        <NuxtLink to="/moment">看看动态</NuxtLink>
        <NuxtLink class="secondary" to="/categories">浏览分类</NuxtLink>
      </div>
    </div>

    <!-- 分页 -->
    <UiPagination
      v-if="articles.length > 0"
      :total="total"
      :current-page="currentPage"
      :page-size="pageSize"
      @change="handlePageChange"
    />
    </section>
  </div>
</template>

<style lang="scss">
@use '@/assets/css/mixins' as *;

// 公用徽章样式
@mixin badge-style {
  .badge-top,
  .badge-essence {
    padding: 2px 4px;
    font-size: 0.8rem;
    color: #fff;
    border-radius: 3px;
  }

  .badge-top {
    background: #e64980;
  }

  .badge-essence {
    background: #fab005;
  }
}

// 文章元信息通用样式
@mixin article-meta-style {
  color: var(--theme-meta-color);
  font-size: 0.9rem;

  i {
    margin: 0 4px 0 0;
  }

  .article-meta {
    &::before {
      content: '|';
      margin: 0 6px;
      color: var(--theme-meta-color);
    }
  }

  .article-meta-link {
    margin: 0 4px;
  }

  .article-meta__categories,
  .article-meta__tags {
    color: var(--theme-meta-color);
    text-decoration: none;
    transition: color 0.2s ease;

    &:hover {
      color: var(--theme-color);
    }
  }
}

// 标题通用样式
@mixin article-title-style {
  display: block;
  margin: 6px 0;
  font-size: 1.55rem;
  line-height: 1.4;
  transition: color 0.2s ease-in-out, transform 0.2s ease-in-out;
}

// 文章列表样式（瀑布流）
.home-page {
  width: 100%;
}

.home-feed {
  min-width: 0;
}

.home-feed-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;

  .eyebrow {
    margin-bottom: 4px;
    color: var(--theme-color);
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
    font-size: 0.72rem;
    font-weight: 700;
    letter-spacing: 0.14em;
  }

  h2 {
    font-size: clamp(1.55rem, 3vw, 2rem);
    font-weight: 600;
  }

  .archive-link {
    display: inline-flex;
    min-height: 44px;
    align-items: center;
    gap: 6px;
    color: var(--theme-meta-color);
    font-size: 0.92rem;

    &:hover {
      color: var(--theme-color);
    }
  }
}

.home-empty {
  display: flex;
  min-height: 280px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 36px 24px;
  border: 1px dashed var(--flec-border);
  border-radius: 14px;
  background: var(--flec-card-bg);
  text-align: center;

  > i {
    margin-bottom: 12px;
    color: var(--theme-color);
    font-size: 2.2rem;
  }

  h3 {
    font-size: 1.25rem;
    font-weight: 600;
  }

  p {
    max-width: 32rem;
    margin-top: 6px;
    color: var(--theme-meta-color);
    line-height: 1.7;
  }

  .empty-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 10px;
    margin-top: 20px;

    a {
      display: inline-flex;
      min-height: 44px;
      align-items: center;
      padding: 0 16px;
      border-radius: 10px;
      background: var(--theme-color);
      color: #fff;

      &.secondary {
        border: 1px solid var(--flec-border);
        background: transparent;
        color: var(--font-color);
      }
    }
  }
}

#post-list {
  position: relative;
  width: 100%;
  min-height: 500px;

  .post-items {
    @extend .cardHover;
    position: relative;
    overflow: hidden;
    width: calc(50% - 8px);

    .post-badge {
      @include badge-style;
      position: absolute;
      top: 10px;
      right: 10px;
      z-index: 10;
      display: flex;
      gap: 4px;
    }

    .post-cover {
      overflow: hidden;
      width: 100%;
      aspect-ratio: 16 / 9;
      height: auto;

      img {
        @extend .imgHover;
      }
    }

    .post-info {
      padding: 30px 30px 25px;

      .article-title {
        @include article-title-style;
      }

      .article-meta-wrap {
        @include article-meta-style;
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        row-gap: 4px;
      }

      .post-desc {
        display: -webkit-box;
        margin-top: 12px;
        overflow: hidden;
        color: var(--theme-meta-color);
        font-size: 0.98rem;
        line-height: 1.75;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 3;
      }
    }

    &:hover .article-title {
      color: var(--theme-color);
    }
  }
}

// 单列布局样式
.single-column-list {
  width: 100%;
  max-width: 900px;
  margin: 0 auto;

  .single-column-item {
    @extend .cardHover;
    display: flex;
    flex-direction: row;
    overflow: hidden;
    width: 100%;
    margin-bottom: 16px;

    .single-column-info {
      position: relative;
      flex: 1;
      padding: 24px 24px 20px;
      min-width: 0;

      .single-column-title {
        @include article-title-style;
      }

      .single-column-meta {
        @include article-meta-style;
        margin: 6px 0;
      }

      .single-column-desc {
        display: -webkit-box;
        margin-top: 12px;
        font-size: 1rem;
        line-height: 1.7;
        overflow: hidden;
        color: var(--theme-meta-color);
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 2;
      }
    }

    &:hover .single-column-title {
      color: var(--theme-color);
    }

    .single-column-cover {
      position: relative;
      flex-shrink: 0;
      width: 40%;
      max-width: 400px;
      overflow: hidden;

      .single-column-badge {
        @include badge-style;
        position: absolute;
        top: 10px;
        right: 10px;
        z-index: 10;
        display: flex;
        gap: 4px;
      }

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }
  }
}

// 响应式设计
@media screen and (max-width: 1024px) {
  #post-list {
    .post-items {
      .post-info {
        padding: 20px 20px 18px;

        .article-title {
          font-size: 1.35rem;
        }

        .article-meta-wrap,
        .single-column-meta {
          font-size: 0.85rem;
        }

        .post-desc,
        .single-column-desc {
          font-size: 0.95rem;
        }
      }
    }
  }

  .single-column-list {
    .single-column-item {
      .single-column-cover {
        width: 35%;
      }

      .single-column-info {
        padding: 18px 18px 16px;
      }
    }
  }
}

@media screen and (max-width: 768px) {
  .home-feed-heading {
    margin-bottom: 16px;
  }

  #post-list {
    .post-items {
      .post-info {
        padding: 16px 16px 14px;

        .article-title {
          font-size: 1.2rem;
          line-height: 1.3;
        }

        .article-meta-wrap {
          font-size: 0.82rem;
          flex-wrap: wrap;
        }

        .post-desc {
          font-size: 0.94rem;
          line-height: 1.6;
        }
      }
    }
  }

  .single-column-list {
    .single-column-item {
      flex-direction: column;

      .single-column-cover {
        width: 100%;
        max-width: none;
        aspect-ratio: 16 / 9;
      }

      .single-column-info {
        padding: 16px 16px 14px;

        .single-column-title {
          font-size: 1.2rem;
        }

        .single-column-meta {
          font-size: 0.82rem;
        }

        .single-column-desc {
          font-size: 0.94rem;
        }
      }
    }
  }
}
</style>
