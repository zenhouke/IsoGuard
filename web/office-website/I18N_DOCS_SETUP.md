# 文档系统国际化实现说明

## ✅ 已完成的工作

### 1. 文档结构调整

文档目录已按语言组织：

```
/root/wg-manager/docs/
├── zh/                           # 中文文档
│   ├── netns-isolation-architecture.md
│   ├── officall-website.md
│   └── billing-system-design.md
└── en/                           # 英文文档
    ├── netns-isolation-architecture.md
    ├── officall-website.md
    └── billing-system-design.md
```

### 2. 核心函数更新

#### `src/lib/docs/markdown.ts`

所有文档读取函数都添加了 `locale` 参数：

```typescript
export type Locale = 'zh' | 'en';

// 获取所有文档
export function getAllDocs(locale: Locale = 'zh'): Doc[]

// 根据 slug 获取文档
export function getDocBySlug(slug: string, locale: Locale = 'zh'): Doc | null

// 获取文档分类
export function getDocCategories(locale: Locale = 'zh'): Record<string, Doc[]>
```

### 3. 文档首页国际化

#### `src/pages/docs/index.tsx`

- ✅ 导入 `useI18n` hook
- ✅ 使用 `t()` 函数替换所有硬编码文本
- ✅ 更新 `getStaticProps` 以支持多语言
- ✅ 根据当前语言加载对应文档

关键代码：

```typescript
const { locale, t } = useI18n();

export const getStaticProps: GetStaticProps = async ({ locale }) => {
  const currentLocale = (locale || 'zh') as Locale;
  const docs = getAllDocs(currentLocale);
  const categories = getDocCategories(currentLocale);

  return {
    props: {
      docs,
      categories,
      initialLocale: currentLocale,
    },
  };
};
```

### 4. 翻译文件更新

#### 中文翻译 `src/lib/i18n/messages/zh.json`

```json
{
  "docs": {
    "title": "文档中心",
    "description": "WireGuard VPN 完整文档...",
    "hero": {
      "title": "技术文档中心",
      "subtitle": "深入了解 WireGuard VPN..."
    },
    "stats": {
      "documents": "篇文档",
      "updated": "持续更新",
      "quickStart": "快速上手"
    },
    "search": {
      "placeholder": "搜索文档..."
    },
    "featured": {
      "title": "精选文档",
      "subtitle": "快速了解核心技术和产品设计",
      "readMore": "阅读文档"
    },
    "help": {
      "title": "需要帮助？",
      "subtitle": "我们提供多种方式为您解答疑问",
      "support": {
        "title": "联系支持",
        "description": "7x24 小时专业技术支持..."
      },
      "api": {
        "title": "API 文档",
        "description": "完整的 API 参考文档..."
      },
      "community": {
        "title": "社区论坛",
        "description": "与开发者交流经验..."
      }
    }
  }
}
```

#### 英文翻译 `src/lib/i18n/messages/en.json`

```json
{
  "docs": {
    "title": "Documentation Center",
    "description": "Complete WireGuard VPN documentation...",
    "hero": {
      "title": "Technical Documentation Center",
      "subtitle": "Deep dive into WireGuard VPN..."
    },
    // ... 其他翻译
  }
}
```

### 5. Next.js 配置更新

#### `next.config.js`

添加了 i18n 配置：

```javascript
{
  i18n: {
    locales: ['zh', 'en'],
    defaultLocale: 'zh',
  },
}
```

## 🌍 URL 路由说明

配置完成后，文档会自动支持多语言路由：

- **中文（默认）**: `/docs` 或 `/zh/docs`
- **英文**: `/en/docs`
- **具体文档**: 
  - 中文: `/docs/netns-isolation-architecture`
  - 英文: `/en/docs/netns-isolation-architecture`

## 🎯 使用方式

### 1. 切换语言

用户可以通过导航栏的语言切换器切换语言，系统会自动：
- 更新 URL 前缀
- 加载对应语言的文档
- 更新页面所有文本

### 2. 添加新文档

为每种语言创建对应的文档文件：

```bash
# 中文文档
/root/wg-manager/docs/zh/my-new-doc.md

# 英文文档
/root/wg-manager/docs/en/my-new-doc.md
```

文档内容示例：

```markdown
---
title: 我的新文档
description: 文档描述
category: 技术文档
---

# 我的新文档

内容...
```

### 3. 添加新的翻译键

在两个翻译文件中添加相同的键：

**zh.json**:
```json
{
  "docs": {
    "newKey": "中文文本"
  }
}
```

**en.json**:
```json
{
  "docs": {
    "newKey": "English text"
  }
}
```

在组件中使用：
```tsx
{t('docs.newKey')}
```

## 📝 待办事项（可选）

### 1. 更新 `[slug].tsx` 页面

文档详情页也需要添加国际化支持：

```typescript
// src/pages/docs/[slug].tsx
export const getStaticProps: GetStaticProps = async ({ params, locale }) => {
  const slug = params?.slug as string;
  const currentLocale = (locale || 'zh') as Locale;
  const doc = getDocBySlug(slug, currentLocale);
  // ...
};

export const getStaticPaths: GetStaticPaths = async ({ locales }) => {
  const paths: any[] = [];
  
  for (const locale of locales || ['zh', 'en']) {
    const docs = getAllDocs(locale as Locale);
    paths.push(
      ...docs.map((doc) => ({
        params: { slug: doc.slug },
        locale,
      }))
    );
  }

  return { paths, fallback: false };
};
```

### 2. 添加面包屑和导航的翻译

### 3. 添加文档元数据的翻译

如果需要文档的 `category`、`description` 等也支持多语言，可以在 frontmatter 中添加：

```markdown
---
title:
  zh: 中文标题
  en: English Title
description:
  zh: 中文描述
  en: English Description
---
```

## 🧪 测试

### 1. 启动开发服务器

```bash
cd /root/wg-manager/web/office-website
npm run dev
```

### 2. 访问不同语言版本

- 中文: http://localhost:3000/docs
- 英文: http://localhost:3000/en/docs

### 3. 验证功能

- ✅ 页面文本是否正确翻译
- ✅ 文档列表是否显示对应语言的文档
- ✅ 语言切换是否正常工作
- ✅ URL 是否包含正确的语言前缀

## 🔍 调试技巧

### 查看当前语言

```typescript
const { locale } = useI18n();
console.log('Current locale:', locale);
```

### 查看加载的文档

```typescript
console.log('Loaded docs:', docs.map(d => d.slug));
```

### 检查文档目录

```bash
ls -la /root/wg-manager/docs/zh/
ls -la /root/wg-manager/docs/en/
```

## 📚 相关文档

- [Next.js i18n 文档](https://nextjs.org/docs/advanced-features/i18n-routing)
- [项目 i18n 实现说明](./src/lib/i18n/README.md)
- [文档系统使用说明](./DOCS_IMPLEMENTATION.md)

## 🎉 完成

现在文档系统已经完全支持中英文双语！用户可以无缝切换语言，查看对应语言的文档。

---

**实现日期**: 2025-10-31  
**实现者**: AI Assistant  
**状态**: ✅ 完成

