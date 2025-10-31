'use client';

import { motion } from 'framer-motion';
import Link from 'next/link';
import { useI18n } from '../../lib/i18n/context';

export default function ArchitectureSection() {
  const { t } = useI18n();
  return (
    <section className="py-20 md:py-32 bg-white">
      <div className="container-custom">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center mb-16"
        >
          <h2 className="section-title">{t('architecture.title')}</h2>
          <p className="section-subtitle">{t('architecture.subtitle')}</p>
        </motion.div>

        <div className="grid lg:grid-cols-2 gap-12 items-center">
          {/* 左侧架构图 */}
          <motion.div
            initial={{ opacity: 0, x: -50 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true }}
            transition={{ duration: 0.6 }}
            className="order-2 lg:order-1"
          >
            <ArchitectureDiagram />
          </motion.div>

          {/* 右侧技术说明 */}
          <motion.div
            initial={{ opacity: 0, x: 50 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true }}
            transition={{ duration: 0.6 }}
            className="order-1 lg:order-2 space-y-6"
          >
            <div className="flex items-start space-x-4">
              <div className="flex-shrink-0 w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <svg className="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                </svg>
              </div>
              <div>
                <h3 className="text-xl font-bold text-gray-900 mb-2">{t('architecture.isolation.title')}</h3>
                <p className="text-gray-600 leading-relaxed">{t('architecture.isolation.desc')}</p>
              </div>
            </div>

            <div className="flex items-start space-x-4">
              <div className="flex-shrink-0 w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <svg className="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                </svg>
              </div>
              <div>
                <h3 className="text-xl font-bold text-gray-900 mb-2">{t('architecture.fault.title')}</h3>
                <p className="text-gray-600 leading-relaxed">{t('architecture.fault.desc')}</p>
              </div>
            </div>

            <div className="flex items-start space-x-4">
              <div className="flex-shrink-0 w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <svg className="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                </svg>
              </div>
              <div>
                <h3 className="text-xl font-bold text-gray-900 mb-2">{t('architecture.config.title')}</h3>
                <p className="text-gray-600 leading-relaxed">{t('architecture.config.desc')}</p>
              </div>
            </div>

            <div className="pt-6">
              <Link href="/product/architecture" className="btn-primary inline-flex items-center">
                {t('architecture.cta')}
                <svg className="w-5 h-5 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                </svg>
              </Link>
            </div>
          </motion.div>
        </div>
      </div>
    </section>
  );
}

function ArchitectureDiagram() {
  return (
    <div className="card p-8">
      <svg viewBox="0 0 500 600" fill="none" xmlns="http://www.w3.org/2000/svg" className="w-full h-auto">
        {/* Root Namespace */}
        <g>
          <rect x="50" y="30" width="400" height="540" rx="12" fill="#f0f9ff" stroke="#0ea5e9" strokeWidth="2" strokeDasharray="8,4" />
          <text x="250" y="60" textAnchor="middle" fill="#0369a1" fontSize="16" fontWeight="bold">
            Root Network Namespace
          </text>
        </g>

        {/* User Namespace 1 */}
        <g>
          <rect x="80" y="100" width="160" height="140" rx="8" fill="white" stroke="#06b6d4" strokeWidth="2" />
          <text x="160" y="125" textAnchor="middle" fill="#0e7490" fontSize="14" fontWeight="bold">
            User NS 1
          </text>
          
          {/* WireGuard Interface */}
          <rect x="100" y="140" width="120" height="30" rx="4" fill="#06b6d4" fillOpacity="0.2" />
          <text x="160" y="160" textAnchor="middle" fill="#0e7490" fontSize="11">
            wg0 (10.0.1.0/24)
          </text>
          
          {/* veth pair */}
          <rect x="100" y="180" width="120" height="30" rx="4" fill="#8b5cf6" fillOpacity="0.2" />
          <text x="160" y="200" textAnchor="middle" fill="#6d28d9" fontSize="11">
            veth-user1
          </text>
        </g>

        {/* User Namespace 2 */}
        <g>
          <rect x="260" y="100" width="160" height="140" rx="8" fill="white" stroke="#06b6d4" strokeWidth="2" />
          <text x="340" y="125" textAnchor="middle" fill="#0e7490" fontSize="14" fontWeight="bold">
            User NS 2
          </text>
          
          <rect x="280" y="140" width="120" height="30" rx="4" fill="#06b6d4" fillOpacity="0.2" />
          <text x="340" y="160" textAnchor="middle" fill="#0e7490" fontSize="11">
            wg0 (10.0.2.0/24)
          </text>
          
          <rect x="280" y="180" width="120" height="30" rx="4" fill="#8b5cf6" fillOpacity="0.2" />
          <text x="340" y="200" textAnchor="middle" fill="#6d28d9" fontSize="11">
            veth-user2
          </text>
        </g>

        {/* Bridge */}
        <g>
          <rect x="150" y="280" width="200" height="50" rx="8" fill="#f59e0b" fillOpacity="0.2" stroke="#f59e0b" strokeWidth="2" />
          <text x="250" y="310" textAnchor="middle" fill="#d97706" fontSize="14" fontWeight="bold">
            Bridge / Router
          </text>
        </g>

        {/* NAT / iptables */}
        <g>
          <rect x="100" y="370" width="140" height="80" rx="8" fill="#ef4444" fillOpacity="0.1" stroke="#ef4444" strokeWidth="2" />
          <text x="170" y="395" textAnchor="middle" fill="#dc2626" fontSize="12" fontWeight="bold">
            iptables Rules
          </text>
          <text x="170" y="415" textAnchor="middle" fill="#991b1b" fontSize="10">
            NAT / Firewall
          </text>
          <text x="170" y="435" textAnchor="middle" fill="#991b1b" fontSize="10">
            QoS / Routing
          </text>
        </g>

        {/* Exit IPs */}
        <g>
          <rect x="260" y="370" width="70" height="35" rx="6" fill="#10b981" />
          <text x="295" y="392" textAnchor="middle" fill="white" fontSize="11" fontWeight="bold">
            IP Pool
          </text>
        </g>
        <g>
          <rect x="260" y="415" width="70" height="35" rx="6" fill="#10b981" />
          <text x="295" y="437" textAnchor="middle" fill="white" fontSize="11" fontWeight="bold">
            IP Pool
          </text>
        </g>

        {/* Internet */}
        <g>
          <ellipse cx="250" cy="520" rx="80" ry="35" fill="#1e3a8a" />
          <text x="250" y="528" textAnchor="middle" fill="white" fontSize="14" fontWeight="bold">
            Internet
          </text>
        </g>

        {/* Connection Lines */}
        <line x1="160" y1="210" x2="160" y2="280" stroke="#8b5cf6" strokeWidth="2" />
        <line x1="340" y1="210" x2="340" y2="280" stroke="#8b5cf6" strokeWidth="2" />
        <line x1="170" y1="330" x2="170" y2="370" stroke="#f59e0b" strokeWidth="2" />
        <line x1="295" y1="330" x2="295" y2="370" stroke="#10b981" strokeWidth="2" />
        <line x1="170" y1="450" x2="220" y2="490" stroke="#ef4444" strokeWidth="2" />
        <line x1="295" y1="450" x2="270" y2="490" stroke="#10b981" strokeWidth="2" />

        {/* Animated data flow */}
        <circle cx="160" cy="240" r="3" fill="#06b6d4">
          <animate attributeName="cy" from="240" to="280" dur="1.5s" repeatCount="indefinite" />
          <animate attributeName="opacity" from="1" to="0" dur="1.5s" repeatCount="indefinite" />
        </circle>
        <circle cx="340" cy="240" r="3" fill="#06b6d4">
          <animate attributeName="cy" from="240" to="280" dur="1.5s" repeatCount="indefinite" begin="0.5s" />
          <animate attributeName="opacity" from="1" to="0" dur="1.5s" repeatCount="indefinite" begin="0.5s" />
        </circle>
      </svg>
    </div>
  );
}

