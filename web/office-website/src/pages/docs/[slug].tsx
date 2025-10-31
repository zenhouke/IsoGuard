import React from 'react';
import { GetStaticPaths, GetStaticProps } from 'next';
import Head from 'next/head';
import Link from 'next/link';
import {
  getAllDocs,
  getDocBySlug,
  getDocCategories,
  generateToc,
  Doc,
  TocItem,
} from '@/lib/docs/markdown';
import MarkdownContent from '@/components/docs/MarkdownContent';
import TableOfContents from '@/components/docs/TableOfContents';
import DocsSidebar from '@/components/docs/DocsSidebar';
import { ChevronLeftIcon, ChevronRightIcon, HomeIcon } from '@heroicons/react/24/outline';

interface DocPageProps {
  doc: Doc;
  allDocs: Doc[];
  categories: Record<string, Doc[]>;
  toc: TocItem[];
  prevDoc: Doc | null;
  nextDoc: Doc | null;
}

export default function DocPage({
  doc,
  allDocs,
  categories,
  toc,
  prevDoc,
  nextDoc,
}: DocPageProps) {
  return (
    <>
      <Head>
        <title>{doc.metadata.title} - WireGuard VPN 文档</title>
        <meta
          name="description"
          content={doc.metadata.description || doc.metadata.title}
        />
      </Head>

      <div className="min-h-screen bg-white">
        {/* Breadcrumb */}
        <div className="border-b border-gray-200 bg-gray-50">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
            <nav className="flex items-center gap-2 text-sm">
              <Link
                href="/"
                className="text-gray-500 hover:text-gray-700 transition-colors"
              >
                <HomeIcon className="w-4 h-4" />
              </Link>
              <ChevronRightIcon className="w-4 h-4 text-gray-400" />
              <Link
                href="/docs"
                className="text-gray-500 hover:text-gray-700 transition-colors"
              >
                文档
              </Link>
              {doc.metadata.category && (
                <>
                  <ChevronRightIcon className="w-4 h-4 text-gray-400" />
                  <span className="text-gray-500">{doc.metadata.category}</span>
                </>
              )}
              <ChevronRightIcon className="w-4 h-4 text-gray-400" />
              <span className="text-gray-900 font-medium">
                {doc.metadata.title}
              </span>
            </nav>
          </div>
        </div>

        {/* Main Content */}
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div className="flex gap-8">
            {/* Left Sidebar - Docs Navigation */}
            <DocsSidebar
              docs={allDocs}
              categories={categories}
              currentSlug={doc.slug}
            />

            {/* Main Content */}
            <main className="flex-1 min-w-0">
              {/* Document Header */}
              <header className="mb-8 pb-8 border-b border-gray-200">
                <h1 className="text-4xl font-bold text-gray-900 mb-4">
                  {doc.metadata.title}
                </h1>
                {doc.metadata.description && (
                  <p className="text-xl text-gray-600 leading-relaxed">
                    {doc.metadata.description}
                  </p>
                )}
                {(doc.metadata.author || doc.metadata.date) && (
                  <div className="flex items-center gap-4 mt-4 text-sm text-gray-500">
                    {doc.metadata.author && (
                      <span>作者: {doc.metadata.author}</span>
                    )}
                    {doc.metadata.date && (
                      <span>更新时间: {doc.metadata.date}</span>
                    )}
                  </div>
                )}
              </header>

              {/* Document Content */}
              <MarkdownContent content={doc.content} />

              {/* Navigation Footer */}
              <div className="mt-12 pt-8 border-t border-gray-200">
                <div className="grid grid-cols-2 gap-4">
                  {prevDoc ? (
                    <Link
                      href={`/docs/${prevDoc.slug}`}
                      className="group block p-4 border border-gray-200 rounded-lg hover:border-blue-300 hover:shadow-md transition-all"
                    >
                      <div className="flex items-center gap-2 text-sm text-gray-500 mb-1">
                        <ChevronLeftIcon className="w-4 h-4" />
                        <span>上一篇</span>
                      </div>
                      <div className="font-medium text-gray-900 group-hover:text-blue-600 transition-colors">
                        {prevDoc.metadata.title}
                      </div>
                    </Link>
                  ) : (
                    <div></div>
                  )}
                  {nextDoc ? (
                    <Link
                      href={`/docs/${nextDoc.slug}`}
                      className="group block p-4 border border-gray-200 rounded-lg hover:border-blue-300 hover:shadow-md transition-all text-right"
                    >
                      <div className="flex items-center justify-end gap-2 text-sm text-gray-500 mb-1">
                        <span>下一篇</span>
                        <ChevronRightIcon className="w-4 h-4" />
                      </div>
                      <div className="font-medium text-gray-900 group-hover:text-blue-600 transition-colors">
                        {nextDoc.metadata.title}
                      </div>
                    </Link>
                  ) : (
                    <div></div>
                  )}
                </div>
              </div>

              {/* Feedback */}
              <div className="mt-8 p-6 bg-gray-50 rounded-lg">
                <p className="text-sm text-gray-700 mb-4">
                  这篇文档对您有帮助吗？
                </p>
                <div className="flex gap-4">
                  <button className="px-4 py-2 bg-white border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors">
                    👍 有帮助
                  </button>
                  <button className="px-4 py-2 bg-white border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors">
                    👎 需要改进
                  </button>
                </div>
              </div>
            </main>

            {/* Right Sidebar - Table of Contents */}
            {toc.length > 0 && (
              <div className="hidden xl:block w-64 flex-shrink-0">
                <TableOfContents items={toc} />
              </div>
            )}
          </div>
        </div>
      </div>
    </>
  );
}

export const getStaticPaths: GetStaticPaths = async () => {
  const docs = getAllDocs();
  const paths = docs.map((doc) => ({
    params: { slug: doc.slug },
  }));

  return {
    paths,
    fallback: false,
  };
};

export const getStaticProps: GetStaticProps = async ({ params }) => {
  const slug = params?.slug as string;
  const doc = getDocBySlug(slug);

  if (!doc) {
    return {
      notFound: true,
    };
  }

  const allDocs = getAllDocs();
  const categories = getDocCategories();
  const toc = generateToc(doc.content);

  // 找到上一篇和下一篇文档
  const currentIndex = allDocs.findIndex((d) => d.slug === slug);
  const prevDoc = currentIndex > 0 ? allDocs[currentIndex - 1] : null;
  const nextDoc =
    currentIndex < allDocs.length - 1 ? allDocs[currentIndex + 1] : null;

  return {
    props: {
      doc,
      allDocs,
      categories,
      toc,
      prevDoc,
      nextDoc,
    },
  };
};

