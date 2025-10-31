import { useState } from 'react';
import Head from 'next/head';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { GetServerSideProps } from 'next';
import { useI18n, type Locale } from '../lib/i18n/context';
import { mockSignup } from '../lib/auth/mockAuthService';
import AuthLanguageSwitcher from '../components/auth/LanguageSwitcher';
import zhMessages from '../lib/i18n/messages/zh.json';
import enMessages from '../lib/i18n/messages/en.json';

interface SignupPageProps {
  initialLocale: Locale;
  title: string;
  subtitle: string;
}

export default function SignupPage({ title, subtitle }: SignupPageProps) {
  const { t } = useI18n();
  const router = useRouter();
  
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    password: '',
    confirmPassword: '',
    agreeToTerms: false,
  });
  
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);

  const validateForm = () => {
    const newErrors: Record<string, string> = {};

    if (!formData.name.trim()) {
      newErrors.name = t('auth.signup.errors.nameRequired');
    }

    if (!formData.email) {
      newErrors.email = t('auth.signup.errors.emailRequired');
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.email)) {
      newErrors.email = t('auth.signup.errors.emailInvalid');
    }

    if (!formData.password) {
      newErrors.password = t('auth.signup.errors.passwordRequired');
    } else if (formData.password.length < 6) {
      newErrors.password = t('auth.signup.errors.passwordMinLength');
    }

    if (!formData.confirmPassword) {
      newErrors.confirmPassword = t('auth.signup.errors.confirmPasswordRequired');
    } else if (formData.password !== formData.confirmPassword) {
      newErrors.confirmPassword = t('auth.signup.errors.passwordMismatch');
    }

    if (!formData.agreeToTerms) {
      newErrors.agreeToTerms = t('auth.signup.errors.termsRequired');
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) return;

    setIsLoading(true);
    setErrors({});

    try {
      const response = await mockSignup({
        name: formData.name,
        email: formData.email,
        password: formData.password,
      });
      
      if (response.success) {
        alert(t('auth.signup.success'));
        router.push('/dashboard');
      } else {
        setErrors({ general: response.error || t('auth.signup.errors.signupFailed') });
      }
    } catch (error) {
      setErrors({ general: t('auth.signup.errors.signupFailed') });
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <Head>
        <title>{title}</title>
        <meta name="description" content={subtitle} />
      </Head>

      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-primary/5 via-secondary/5 to-accent/5 py-12 px-4 sm:px-6 lg:px-8">
        <AuthLanguageSwitcher />
        <div className="max-w-md w-full space-y-6 bg-white p-8 rounded-2xl shadow-2xl">
          <div className="text-center">
            <Link href="/" className="inline-flex items-center justify-center space-x-2">
              <span className="text-2xl font-bold text-primary-900">WireGuard VPN</span>
            </Link>
            <h2 className="mt-6 text-3xl font-bold text-gray-900">{t('auth.signup.title')}</h2>
            <p className="mt-2 text-sm text-gray-600">{t('auth.signup.subtitle')}</p>
          </div>
          
          <form className="mt-6 space-y-4" onSubmit={handleSubmit}>
            {errors.general && (
              <div className="bg-red-50 border border-red-200 text-red-600 px-4 py-3 rounded-lg text-sm">
                {errors.general}
              </div>
            )}

            <div>
              <label htmlFor="name" className="block text-sm font-medium text-gray-700 mb-1">{t('auth.signup.name')}</label>
              <input
                id="name"
                type="text"
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                className="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary"
                placeholder={t('auth.signup.namePlaceholder')}
              />
              {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
            </div>

            <div>
              <label htmlFor="email" className="block text-sm font-medium text-gray-700 mb-1">{t('auth.signup.email')}</label>
              <input
                id="email"
                type="email"
                value={formData.email}
                onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                className="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary"
                placeholder={t('auth.signup.emailPlaceholder')}
              />
              {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email}</p>}
            </div>

            <div>
              <label htmlFor="password" className="block text-sm font-medium text-gray-700 mb-1">{t('auth.signup.password')}</label>
              <input
                id="password"
                type={showPassword ? 'text' : 'password'}
                value={formData.password}
                onChange={(e) => setFormData({ ...formData, password: e.target.value })}
                className="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary"
                placeholder={t('auth.signup.passwordPlaceholder')}
              />
              {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
            </div>

            <div>
              <label htmlFor="confirmPassword" className="block text-sm font-medium text-gray-700 mb-1">{t('auth.signup.confirmPassword')}</label>
              <input
                id="confirmPassword"
                type={showConfirmPassword ? 'text' : 'password'}
                value={formData.confirmPassword}
                onChange={(e) => setFormData({ ...formData, confirmPassword: e.target.value })}
                className="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary"
                placeholder={t('auth.signup.confirmPasswordPlaceholder')}
              />
              {errors.confirmPassword && <p className="mt-1 text-sm text-red-600">{errors.confirmPassword}</p>}
            </div>

            <div className="flex items-start">
              <input
                id="agree-terms"
                type="checkbox"
                checked={formData.agreeToTerms}
                onChange={(e) => setFormData({ ...formData, agreeToTerms: e.target.checked })}
                className="h-4 w-4 text-primary focus:ring-primary border-gray-300 rounded"
              />
              <label htmlFor="agree-terms" className="ml-2 text-sm text-gray-700">
                {t('auth.signup.agreeToTerms')}
              </label>
            </div>
            {errors.agreeToTerms && <p className="text-sm text-red-600">{errors.agreeToTerms}</p>}

            <button
              type="submit"
              disabled={isLoading}
              className="w-full py-3 px-4 border border-transparent text-sm font-medium rounded-lg text-white bg-primary hover:bg-primary/90 disabled:opacity-50"
            >
              {isLoading ? t('auth.signup.signingUp') : t('auth.signup.signUpButton')}
            </button>

            <div className="text-center">
              <p className="text-sm text-gray-600">
                {t('auth.signup.haveAccount')}{' '}
                <Link href="/login" className="font-medium text-primary hover:text-primary/80">
                  {t('auth.signup.login')}
                </Link>
              </p>
            </div>
          </form>
        </div>
      </div>
    </>
  );
}

export const getServerSideProps: GetServerSideProps = async (context) => {
  const cookieLocale = context.req.cookies.locale as Locale | undefined;
  const initialLocale: Locale = cookieLocale === 'en' || cookieLocale === 'zh' ? cookieLocale : 'zh';
  
  const messages = initialLocale === 'zh' ? zhMessages : enMessages;

  return {
    props: {
      initialLocale,
      title: messages.auth.signup.title + ' - WireGuard VPN',
      subtitle: messages.auth.signup.subtitle,
    },
  };
};
