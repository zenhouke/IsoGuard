import React, { useEffect, useState } from 'react';
import { TocItem } from '@/lib/docs/markdown';

interface TableOfContentsProps {
  items: TocItem[];
}

export default function TableOfContents({ items }: TableOfContentsProps) {
  const [activeId, setActiveId] = useState<string>('');

  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            setActiveId(entry.target.id);
          }
        });
      },
      {
        rootMargin: '-80px 0px -80% 0px',
      }
    );

    // 观察所有标题元素
    items.forEach(({ id }) => {
      const element = document.getElementById(id);
      if (element) {
        observer.observe(element);
      }
    });

    return () => observer.disconnect();
  }, [items]);

  if (items.length === 0) return null;

  return (
    <nav className="sticky top-24 max-h-[calc(100vh-6rem)] overflow-y-auto">
      <h3 className="text-sm font-semibold text-gray-900 mb-4 uppercase tracking-wide">
        目录
      </h3>
      <ul className="space-y-2 text-sm border-l-2 border-gray-200">
        {items.map((item) => {
          const isActive = activeId === item.id;
          const paddingLeft = (item.level - 2) * 12 + 16; // 基础 padding 16px，每级增加 12px

          return (
            <li key={item.id} style={{ paddingLeft: `${paddingLeft}px` }}>
              <a
                href={`#${item.id}`}
                className={`block py-1 transition-colors hover:text-blue-600 ${
                  isActive
                    ? 'text-blue-600 font-medium border-l-2 border-blue-600 -ml-0.5'
                    : 'text-gray-600'
                }`}
                onClick={(e) => {
                  e.preventDefault();
                  document.getElementById(item.id)?.scrollIntoView({
                    behavior: 'smooth',
                    block: 'start',
                  });
                  window.history.pushState(null, '', `#${item.id}`);
                }}
              >
                {item.text}
              </a>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

