'use client';

import { motion } from 'framer-motion';
import Link from 'next/link';
import { useI18n } from '../../lib/i18n/context';

export default function HeroSection() {
  const { t } = useI18n();
  return (
    <section className="relative min-h-screen flex items-center justify-center bg-white overflow-hidden pt-20">
      {/* 背景装饰 */}
      <div className="absolute inset-0 overflow-hidden">
        <div className="absolute top-1/4 -left-1/4 w-96 h-96 bg-primary-200 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob"></div>
        <div className="absolute top-1/3 -right-1/4 w-96 h-96 bg-secondary-200 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob animation-delay-2000"></div>
        <div className="absolute -bottom-1/4 left-1/3 w-96 h-96 bg-accent-200 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob animation-delay-4000"></div>
      </div>

      <div className="container-custom relative z-10">
        <div className="grid lg:grid-cols-2 gap-12 items-center">
          {/* 左侧内容 */}
          <motion.div
            initial={{ opacity: 0, x: -50 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ duration: 0.6 }}
            className="text-center lg:text-left"
          >
            <h1 className="text-4xl md:text-5xl lg:text-6xl font-bold text-gray-900 mb-6 leading-tight">
              {t('hero.title').replace('{highlight}', t('hero.highlight'))}
            </h1>

            <p className="text-lg md:text-xl text-gray-600 mb-8 max-w-2xl">
              {t('hero.subtitle')}
            </p>

            {/* CTA 按钮 */}
            <div className="flex flex-col sm:flex-row gap-4 justify-center lg:justify-start mb-8">
              <Link href="/signup" className="btn-primary text-center">
                {t('hero.cta')}
              </Link>
              <button className="btn-secondary text-center">
                {t('hero.demo')}
              </button>
            </div>

            {/* 信任元素 */}
            <div className="flex items-center justify-center lg:justify-start space-x-2">
              <div className="flex">
                {[...Array(5)].map((_, i) => (
                  <svg
                    key={i}
                    className="w-5 h-5 text-yellow-400"
                    fill="currentColor"
                    viewBox="0 0 20 20"
                  >
                    <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
                  </svg>
                ))}
              </div>
              <span className="text-gray-600 font-semibold ml-2">
                {t('hero.sla')}
              </span>
            </div>
          </motion.div>

          {/* 右侧插图 */}
          <motion.div
            initial={{ opacity: 0, x: 50 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ duration: 0.6, delay: 0.2 }}
            className="relative"
          >
            <NetworkTopologySVG />
          </motion.div>
        </div>
      </div>

      {/* 滚动提示 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.6, delay: 0.8, repeat: Infinity, repeatType: 'reverse' }}
        className="absolute bottom-8 left-1/2 transform -translate-x-1/2"
      >
        <svg
          className="w-6 h-6 text-gray-400"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth={2}
            d="M19 14l-7 7m0 0l-7-7m7 7V3"
          />
        </svg>
      </motion.div>
    </section>
  );
}

// 网络拓扑图 SVG 组件
function NetworkTopologySVG() {
  return (
    <svg
      viewBox="0 0 600 500"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className="w-full h-auto drop-shadow-2xl"
    >
      {/* 主服务器 */}
      <g>
        <rect x="250" y="50" width="100" height="80" rx="8" fill="#1e3a8a" />
        <text x="300" y="95" textAnchor="middle" fill="white" fontSize="14" fontWeight="bold">
          VPN Server
        </text>
      </g>

      {/* 命名空间 1 */}
      <g>
        <rect x="50" y="200" width="120" height="100" rx="8" fill="#06b6d4" fillOpacity="0.2" stroke="#06b6d4" strokeWidth="2" />
        <text x="110" y="230" textAnchor="middle" fill="#0e7490" fontSize="12" fontWeight="bold">
          Namespace 1
        </text>
        <circle cx="110" cy="260" r="20" fill="#06b6d4" />
        <text x="110" y="265" textAnchor="middle" fill="white" fontSize="10">
          User 1
        </text>
      </g>

      {/* 命名空间 2 */}
      <g>
        <rect x="240" y="200" width="120" height="100" rx="8" fill="#06b6d4" fillOpacity="0.2" stroke="#06b6d4" strokeWidth="2" />
        <text x="300" y="230" textAnchor="middle" fill="#0e7490" fontSize="12" fontWeight="bold">
          Namespace 2
        </text>
        <circle cx="300" cy="260" r="20" fill="#06b6d4" />
        <text x="300" y="265" textAnchor="middle" fill="white" fontSize="10">
          User 2
        </text>
      </g>

      {/* 命名空间 3 */}
      <g>
        <rect x="430" y="200" width="120" height="100" rx="8" fill="#06b6d4" fillOpacity="0.2" stroke="#06b6d4" strokeWidth="2" />
        <text x="490" y="230" textAnchor="middle" fill="#0e7490" fontSize="12" fontWeight="bold">
          Namespace 3
        </text>
        <circle cx="490" cy="260" r="20" fill="#06b6d4" />
        <text x="490" y="265" textAnchor="middle" fill="white" fontSize="10">
          User 3
        </text>
      </g>

      {/* 出口 IP */}
      <g>
        <rect x="80" y="370" width="60" height="40" rx="4" fill="#f59e0b" />
        <text x="110" y="395" textAnchor="middle" fill="white" fontSize="10" fontWeight="bold">
          IP 1
        </text>
      </g>
      <g>
        <rect x="270" y="370" width="60" height="40" rx="4" fill="#f59e0b" />
        <text x="300" y="395" textAnchor="middle" fill="white" fontSize="10" fontWeight="bold">
          IP 2
        </text>
      </g>
      <g>
        <rect x="460" y="370" width="60" height="40" rx="4" fill="#f59e0b" />
        <text x="490" y="395" textAnchor="middle" fill="white" fontSize="10" fontWeight="bold">
          IP 3
        </text>
      </g>

      {/* 连接线 - 服务器到命名空间 */}
      <line x1="300" y1="130" x2="110" y2="200" stroke="#1e3a8a" strokeWidth="2" strokeDasharray="5,5">
        <animate attributeName="stroke-dashoffset" from="10" to="0" dur="1s" repeatCount="indefinite" />
      </line>
      <line x1="300" y1="130" x2="300" y2="200" stroke="#1e3a8a" strokeWidth="2" strokeDasharray="5,5">
        <animate attributeName="stroke-dashoffset" from="10" to="0" dur="1s" repeatCount="indefinite" />
      </line>
      <line x1="300" y1="130" x2="490" y2="200" stroke="#1e3a8a" strokeWidth="2" strokeDasharray="5,5">
        <animate attributeName="stroke-dashoffset" from="10" to="0" dur="1s" repeatCount="indefinite" />
      </line>

      {/* 连接线 - 命名空间到出口IP */}
      <line x1="110" y1="300" x2="110" y2="370" stroke="#06b6d4" strokeWidth="2" />
      <line x1="300" y1="300" x2="300" y2="370" stroke="#06b6d4" strokeWidth="2" />
      <line x1="490" y1="300" x2="490" y2="370" stroke="#06b6d4" strokeWidth="2" />

      {/* 数据流动指示器 */}
      <circle cx="110" cy="150" r="4" fill="#f59e0b">
        <animate attributeName="cy" from="150" to="200" dur="2s" repeatCount="indefinite" />
        <animate attributeName="opacity" from="1" to="0" dur="2s" repeatCount="indefinite" />
      </circle>
      <circle cx="300" cy="150" r="4" fill="#f59e0b">
        <animate attributeName="cy" from="150" to="200" dur="2s" repeatCount="indefinite" begin="0.5s" />
        <animate attributeName="opacity" from="1" to="0" dur="2s" repeatCount="indefinite" begin="0.5s" />
      </circle>
      <circle cx="490" cy="150" r="4" fill="#f59e0b">
        <animate attributeName="cy" from="150" to="200" dur="2s" repeatCount="indefinite" begin="1s" />
        <animate attributeName="opacity" from="1" to="0" dur="2s" repeatCount="indefinite" begin="1s" />
      </circle>
    </svg>
  );
}

// 动画样式已在 globals.css 中定义

