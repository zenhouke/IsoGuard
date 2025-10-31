'use client';

import { motion } from 'framer-motion';
import { useState, useEffect } from 'react';
import { useI18n } from '../../lib/i18n/context';

const stats = [
  { value: 99.9, suffix: '%', labelKey: 'stats.availability' },
  { value: 20, suffix: 'ms', labelKey: 'stats.latency' },
  { value: 5000, suffix: '+', labelKey: 'stats.activeUsers' },
  { value: 24, suffix: '/7', labelKey: 'stats.support' },
  { value: 10, suffix: 'Gbps', labelKey: 'stats.bandwidth' },
  { value: 15, suffix: '+', labelKey: 'stats.globalNodes' },
];

function Counter({ value, duration = 2000 }: { value: number; duration?: number }) {
  const [count, setCount] = useState(0);

  useEffect(() => {
    let startTime: number;
    let animationFrame: number;

    const animate = (timestamp: number) => {
      if (!startTime) startTime = timestamp;
      const progress = Math.min((timestamp - startTime) / duration, 1);
      
      setCount(Math.floor(progress * value));

      if (progress < 1) {
        animationFrame = requestAnimationFrame(animate);
      }
    };

    animationFrame = requestAnimationFrame(animate);

    return () => cancelAnimationFrame(animationFrame);
  }, [value, duration]);

  return <span>{count}</span>;
}

export default function StatsSection() {
  const { t } = useI18n();
  return (
    <section className="py-20 md:py-32 bg-white relative overflow-hidden">
      {/* 背景装饰 */}
      <div className="absolute inset-0 opacity-5">
        <svg className="w-full h-full" xmlns="http://www.w3.org/2000/svg">
          <defs>
            <pattern id="grid" width="40" height="40" patternUnits="userSpaceOnUse">
              <path d="M 40 0 L 0 0 0 40" fill="none" stroke="currentColor" strokeWidth="1"/>
            </pattern>
          </defs>
          <rect width="100%" height="100%" fill="url(#grid)" />
        </svg>
      </div>

      <div className="container-custom relative z-10">
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-8">
          {stats.map((stat, index) => (
            <motion.div
              key={stat.labelKey}
              initial={{ opacity: 0, y: 30 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: index * 0.1 }}
              className="text-center"
            >
              <div className="text-4xl md:text-5xl font-bold mb-2 text-primary-600">
                <Counter value={stat.value} />
                <span>{stat.suffix}</span>
              </div>
              <div className="text-gray-600 text-sm md:text-base">
                {t(stat.labelKey)}
              </div>
            </motion.div>
          ))}
        </div>
      </div>
    </section>
  );
}

