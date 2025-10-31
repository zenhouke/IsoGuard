import fs from 'fs';
import path from 'path';
import matter from 'gray-matter';

export type Locale = 'zh' | 'en';

export interface DocMetadata {
  title: string;
  description?: string;
  order?: number;
  category?: string;
  author?: string;
  date?: string;
}

export interface Doc {
  slug: string;
  metadata: DocMetadata;
  content: string;
}

const docsBaseDirectory = path.join(process.cwd(), '../../docs');

/**
 * 获取指定语言的文档目录
 */
function getDocsDirectory(locale: Locale = 'zh'): string {
  return path.join(docsBaseDirectory, locale);
}

/**
 * 获取所有文档
 */
export function getAllDocs(locale: Locale = 'zh'): Doc[] {
  try {
    const docsDirectory = getDocsDirectory(locale);
    const fileNames = fs.readdirSync(docsDirectory);
    const allDocs = fileNames
      .filter((fileName) => fileName.endsWith('.md'))
      .map((fileName) => {
        const slug = fileName.replace(/\.md$/, '');
        return getDocBySlug(slug, locale);
      })
      .filter((doc): doc is Doc => doc !== null);

    // 按 order 排序，如果没有 order 则按标题排序
    return allDocs.sort((a, b) => {
      if (a.metadata.order !== undefined && b.metadata.order !== undefined) {
        return a.metadata.order - b.metadata.order;
      }
      return a.metadata.title.localeCompare(b.metadata.title);
    });
  } catch (error) {
    console.error('Error reading docs directory:', error);
    return [];
  }
}

/**
 * 根据 slug 获取文档
 */
export function getDocBySlug(slug: string, locale: Locale = 'zh'): Doc | null {
  try {
    const docsDirectory = getDocsDirectory(locale);
    const fullPath = path.join(docsDirectory, `${slug}.md`);
    
    if (!fs.existsSync(fullPath)) {
      return null;
    }

    const fileContents = fs.readFileSync(fullPath, 'utf8');
    const { data, content } = matter(fileContents);

    // 从内容中提取第一个标题作为默认标题
    const titleMatch = content.match(/^#\s+(.+)$/m);
    const defaultTitle = titleMatch ? titleMatch[1] : slug;

    // 过滤掉 undefined 值，Next.js 无法序列化 undefined
    const metadata: DocMetadata = {
      title: data.title || defaultTitle,
    };

    if (data.description) metadata.description = data.description;
    if (data.order !== undefined) metadata.order = data.order;
    if (data.category) metadata.category = data.category;
    if (data.author) metadata.author = data.author;
    if (data.date) metadata.date = data.date;

    return {
      slug,
      metadata,
      content,
    };
  } catch (error) {
    console.error(`Error reading doc ${slug}:`, error);
    return null;
  }
}

/**
 * 获取文档分类
 */
export function getDocCategories(locale: Locale = 'zh'): Record<string, Doc[]> {
  const docs = getAllDocs(locale);
  const categories: Record<string, Doc[]> = {};

  docs.forEach((doc) => {
    const category = doc.metadata.category || (locale === 'zh' ? '其他' : 'Others');
    if (!categories[category]) {
      categories[category] = [];
    }
    categories[category].push(doc);
  });

  return categories;
}

/**
 * 生成目录结构
 */
export interface TocItem {
  id: string;
  text: string;
  level: number;
}

/**
 * 检测文本是否包含中文字符
 */
function hasChinese(text: string): boolean {
  return /[\u4e00-\u9fa5]/.test(text);
}

/**
 * 生成 slug（与 rehype-slug 兼容）
 * 根据文本语言自动选择策略：
 * - 中文标题：保留中文字符
 * - 英文标题：转为纯小写英文
 */
function slugify(text: string): string {
  const containsChinese = hasChinese(text);
  
  if (containsChinese) {
    // 中文标题：保留中文、字母、数字，移除特殊符号
    return text
      .toLowerCase()
      .trim()
      // 移除特殊字符，但保留中文、字母、数字、空格和连字符
      .replace(/[^\u4e00-\u9fa5a-z0-9\s-]/gi, '')
      // 将多个空格替换为单个连字符
      .replace(/\s+/g, '-')
      // 移除开头和结尾的连字符
      .replace(/^-+|-+$/g, '');
  } else {
    // 英文标题：标准 GitHub slug 风格
    return text
      .toLowerCase()
      .trim()
      // 移除所有非字母数字字符（除了空格和连字符）
      .replace(/[^a-z0-9\s-]/g, '')
      // 将多个空格替换为单个连字符
      .replace(/\s+/g, '-')
      // 将多个连字符替换为单个
      .replace(/-+/g, '-')
      // 移除开头和结尾的连字符
      .replace(/^-+|-+$/g, '');
  }
}

export function generateToc(content: string): TocItem[] {
  const headingRegex = /^(#{2,4})\s+(.+)$/gm;
  const toc: TocItem[] = [];
  let match;

  while ((match = headingRegex.exec(content)) !== null) {
    const level = match[1].length;
    const text = match[2];
    const id = slugify(text);

    toc.push({ id, text, level });
  }

  return toc;
}

