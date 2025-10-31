'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { motion, AnimatePresence } from 'framer-motion';
import { useI18n } from '../../lib/i18n/context';
import LanguageSwitcher from './LanguageSwitcher';

export default function Navbar() {
  const [isScrolled, setIsScrolled] = useState(false);
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const { t } = useI18n();

  useEffect(() => {
    const handleScroll = () => {
      setIsScrolled(window.scrollY > 10);
    };
    window.addEventListener('scroll', handleScroll);
    return () => window.removeEventListener('scroll', handleScroll);
  }, []);

  const linkClass = "text-gray-700 hover:text-primary-900 transition-colors font-medium";

  return (
    <nav
      className={`fixed top-0 left-0 right-0 z-50 transition-all duration-300 ${
        isScrolled ? 'bg-white/95 backdrop-blur-sm shadow-md' : 'bg-transparent'
      }`}
    >
      <div className="container-custom">
        <div className="flex items-center justify-between h-16 md:h-20">
          {/* Logo */}
          <Link href="/" className="flex items-center space-x-2 group">
            <svg
              className="w-8 h-8 md:w-10 md:h-10"
              viewBox="0 0 40 40"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M20 4L4 12V20C4 28.837 10.268 36.444 20 38C29.732 36.444 36 28.837 36 20V12L20 4Z"
                fill="#1e3a8a"
                className="group-hover:fill-primary-700 transition-colors"
              />
              <path
                d="M20 10L10 15V20C10 25.523 13.582 30.222 20 31.5C26.418 30.222 30 25.523 30 20V15L20 10Z"
                fill="#06b6d4"
                className="group-hover:fill-secondary-500 transition-colors"
              />
              <circle cx="20" cy="20" r="4" fill="white" />
            </svg>
            <span className="text-xl md:text-2xl font-bold text-primary-900">
              WireGuard VPN
            </span>
          </Link>

          {/* Desktop Navigation */}
          <div className="hidden md:flex items-center space-x-8">
            <Link href="/" className={linkClass}>
              {t('Navbar.home')}
            </Link>
            <Link href="/pricing" className={linkClass}>
              {t('Navbar.pricing')}
            </Link>
            <Link href="/solutions" className={linkClass}>
              {t('Navbar.solutions')}
            </Link>
            <Link href="/docs" className={linkClass}>
              {t('Navbar.docs')}
            </Link>
            <Link href="/blog" className={linkClass}>
              {t('Navbar.blog')}
            </Link>
            <LanguageSwitcher />
            <Link href="/login" className={linkClass}>
              {t('Navbar.login')}
            </Link>
            <Link href="/signup" className="btn-primary">
              {t('Navbar.freeTrial')}
            </Link>
          </div>

          {/* Mobile Menu Button */}
          <button
            className="md:hidden p-2 rounded-lg hover:bg-gray-100 transition-colors"
            onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
            aria-label="Toggle menu"
          >
            <svg
              className="w-6 h-6"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              {isMobileMenuOpen ? (
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M6 18L18 6M6 6l12 12"
                />
              ) : (
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M4 6h16M4 12h16M4 18h16"
                />
              )}
            </svg>
          </button>
        </div>

        {/* Mobile Menu */}
        <AnimatePresence>
          {isMobileMenuOpen && (
            <motion.div
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: 'auto' }}
              exit={{ opacity: 0, height: 0 }}
              transition={{ duration: 0.2 }}
              className="md:hidden overflow-hidden"
            >
              <div className="py-4 space-y-4">
                <Link
                  href="/"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.product')}
                </Link>
                <Link
                  href="/pricing"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.pricing')}
                </Link>
                <Link
                  href="/solutions"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.solutions')}
                </Link>
                <Link
                  href="/docs"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.docs')}
                </Link>
                <Link
                  href="/blog"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.blog')}
                </Link>
                <div className="py-2">
                  <LanguageSwitcher />
                </div>
                <Link
                  href="/login"
                  className="block py-2 text-gray-700 hover:text-primary-900 transition-colors"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.login')}
                </Link>
                <Link
                  href="/signup"
                  className="block w-full text-center btn-primary"
                  onClick={() => setIsMobileMenuOpen(false)}
                >
                  {t('Navbar.freeTrial')}
                </Link>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </nav>
  );
}
