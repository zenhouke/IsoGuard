import React from 'react';
import Link from 'next/link';
import { Doc } from '@/lib/docs/markdown';
import { DocumentTextIcon, FolderIcon } from '@heroicons/react/24/outline';

interface DocsSidebarProps {
  docs: Doc[];
  categories: Record<string, Doc[]>;
  currentSlug?: string;
}

export default function DocsSidebar({
  docs,
  categories,
  currentSlug,
}: DocsSidebarProps) {
  const hasCategories = Object.keys(categories).length > 1;

  return (
    <aside className="w-64 flex-shrink-0 sticky top-20 h-[calc(100vh-5rem)] overflow-y-auto">
      <nav className="space-y-8 py-6 pr-8">
        <div>
          <h2 className="text-lg font-bold text-gray-900 mb-4">文档</h2>
        </div>

        {hasCategories ? (
          // 按分类显示
          Object.entries(categories).map(([category, categoryDocs]) => (
            <div key={category}>
              <div className="flex items-center gap-2 mb-3">
                <FolderIcon className="w-5 h-5 text-gray-500" />
                <h3 className="font-semibold text-gray-900">{category}</h3>
              </div>
              <ul className="space-y-2 ml-7">
                {categoryDocs.map((doc) => {
                  const isActive = doc.slug === currentSlug;
                  return (
                    <li key={doc.slug}>
                      <Link
                        href={`/docs/${doc.slug}`}
                        className={`block py-2 px-3 rounded-lg transition-colors ${
                          isActive
                            ? 'bg-blue-50 text-blue-700 font-medium'
                            : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900'
                        }`}
                      >
                        <div className="flex items-center gap-2">
                          <DocumentTextIcon className="w-4 h-4 flex-shrink-0" />
                          <span className="truncate">{doc.metadata.title}</span>
                        </div>
                        {doc.metadata.description && (
                          <p className="text-xs text-gray-500 mt-1 line-clamp-2">
                            {doc.metadata.description}
                          </p>
                        )}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </div>
          ))
        ) : (
          // 无分类时直接显示列表
          <ul className="space-y-2">
            {docs.map((doc) => {
              const isActive = doc.slug === currentSlug;
              return (
                <li key={doc.slug}>
                  <Link
                    href={`/docs/${doc.slug}`}
                    className={`block py-2 px-3 rounded-lg transition-colors ${
                      isActive
                        ? 'bg-blue-50 text-blue-700 font-medium'
                        : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900'
                    }`}
                  >
                    <div className="flex items-center gap-2">
                      <DocumentTextIcon className="w-4 h-4 flex-shrink-0" />
                      <span className="truncate">{doc.metadata.title}</span>
                    </div>
                    {doc.metadata.description && (
                      <p className="text-xs text-gray-500 mt-1 line-clamp-2">
                        {doc.metadata.description}
                      </p>
                    )}
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </nav>
    </aside>
  );
}

