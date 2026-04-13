import { useState, useEffect, FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';

type Lang = 'en' | 'ru';
type LoginStep = 'email' | 'code';

const translations = {
  en: {
    nav: {
      signIn: 'Sign In',
    },
    hero: {
      badge: 'Powered by AI Agents',
      headline: 'Build websites\nin minutes',
      sub: 'Vibify is an MCP-enabled tool that lets your AI agent publish beautiful web pages instantly — no coding required.',
      cta: 'Get Started',
    },
    usecases: {
      heading: 'What you can build',
      sub: 'Your AI agent can create any of these in a single conversation.',
      items: [
        {
          title: 'Beautiful Resume',
          desc: 'Let your AI craft a polished, professional resume page that stands out from the crowd.',
        },
        {
          title: 'Wish List',
          desc: 'Share a curated wish list with friends and family — styled, shareable, and always up to date.',
        },
        {
          title: 'Tax Calculator',
          desc: 'Build an interactive calculator that helps people estimate taxes — no backend needed.',
        },
      ],
    },
    howitworks: {
      heading: 'How it works',
      steps: [
        {
          num: '1',
          title: 'Sign in',
          desc: 'Create an account (invite-only for now) and sign in. You\'ll get a personal MCP server URL on your dashboard.',
        },
        {
          num: '2',
          title: 'Connect your AI agent',
          desc: 'Add Vibify as an MCP server in Claude Desktop or Claude Code using the URL from your dashboard. Two tools become available to your agent:',
          tools: [
            { name: 'publish_page', desc: 'Publish or update a static HTML page' },
            { name: 'list_pages', desc: 'List all your published pages with their public URLs' },
          ],
          clients: 'Works with Claude Desktop, Claude Code, and any agent that supports remote MCP servers over SSE.',
        },
        {
          num: '3',
          title: 'Ask your agent to build a site',
          desc: 'Tell your agent what you want — a resume, a calculator, a landing page — and ask it to publish the result to Vibify. Your page goes live at a public URL instantly.',
        },
      ],
    },
    status: {
      heading: 'Current status',
      badge: 'Beta',
      desc: 'Vibify is currently in early access. Accounts are invite-only — reach out to get yours.',
    },
    roadmap: {
      heading: 'Coming soon',
      items: [
        {
          title: 'Stateful pages',
          desc: 'Right now pages are fully static. Backend support for saving user data is on the roadmap.',
        },
        {
          title: 'In-app generation',
          desc: 'Today you generate pages from an external agent. Soon you\'ll be able to build directly inside Vibify.',
        },
        {
          title: 'Access control',
          desc: 'Pages are currently public. We\'re adding per-page access control so you decide who can view them.',
        },
        {
          title: 'Multi-file sites',
          desc: 'Today each project is a single HTML file. Soon you\'ll be able to add images, stylesheets, and scripts as separate assets.',
        },
      ],
    },
    modal: {
      title: 'Sign in to Vibify',
      emailLabel: 'Email',
      emailPlaceholder: 'you@example.com',
      sendCode: 'Send code',
      sending: 'Sending code...',
      codeLabel: 'Code',
      codePlaceholder: '000000',
      codeHint: 'We sent a 6-digit code to',
      signIn: 'Sign in',
      signingIn: 'Signing in…',
      back: 'Back',
      errorSend: 'Failed to send code. Please try again.',
      errorCode: 'Invalid or expired code. Please try again.',
    },
  },
  ru: {
    nav: {
      signIn: 'Войти',
    },
    hero: {
      badge: 'Работает с AI Агентами',
      headline: 'Создавайте сайты\nза минуты',
      sub: 'Vibify — инструмент с поддержкой MCP, который позволяет вашему AI агенту мгновенно публиковать красивые веб-страницы. Без написания кода.',
      cta: 'Начать',
    },
    usecases: {
      heading: 'Что можно создать',
      sub: 'Ваш AI агент может создать любой из этих примеров в одном разговоре.',
      items: [
        {
          title: 'Красивое резюме',
          desc: 'Пусть AI создаст стильную, профессиональную страницу резюме, которая выделит вас среди других.',
        },
        {
          title: 'Список желаний',
          desc: 'Поделитесь списком желаний с друзьями и близкими — оформленным, удобным для просмотра.',
        },
        {
          title: 'Калькулятор налогов',
          desc: 'Создайте интерактивный калькулятор для расчёта налогов — без бэкенда.',
        },
      ],
    },
    howitworks: {
      heading: 'Как это работает',
      steps: [
        {
          num: '1',
          title: 'Войдите в аккаунт',
          desc: 'Создайте аккаунт (сейчас только по приглашению) и войдите. На дашборде вы получите персональный URL MCP-сервера.',
        },
        {
          num: '2',
          title: 'Подключите AI агента',
          desc: 'Добавьте Vibify как MCP-сервер в Claude Desktop или Claude Code, используя URL с дашборда. Агенту станут доступны два инструмента:',
          tools: [
            { name: 'publish_page', desc: 'Опубликовать или обновить статическую HTML-страницу' },
            { name: 'list_pages', desc: 'Получить список всех опубликованных страниц с публичными URL' },
          ],
          clients: 'Работает с Claude Desktop, Claude Code и любым агентом, поддерживающим удалённые MCP-серверы через SSE.',
        },
        {
          num: '3',
          title: 'Попросите агента создать сайт',
          desc: 'Опишите агенту, что хотите — резюме, калькулятор, лендинг — и попросите опубликовать результат в Vibify. Страница сразу получит публичный URL.',
        },
      ],
    },
    status: {
      heading: 'Текущий статус',
      badge: 'Бета',
      desc: 'Vibify находится в раннем доступе. Аккаунты выдаются только по приглашениям — напишите нам, чтобы получить доступ.',
    },
    roadmap: {
      heading: 'В разработке',
      items: [
        {
          title: 'Страницы с состоянием',
          desc: 'Сейчас страницы полностью статические. Поддержка бэкенда для сохранения данных уже в бэклоге.',
        },
        {
          title: 'Генерация внутри приложения',
          desc: 'Сейчас страницы создаются через внешнего агента. Скоро можно будет генерировать прямо в интерфейсе Vibify.',
        },
        {
          title: 'Управление доступом',
          desc: 'Сейчас страницы публичны. Мы добавим возможность ограничивать доступ к каждой странице.',
        },
        {
          title: 'Многофайловые сайты',
          desc: 'Сейчас каждый проект — это один HTML-файл. Скоро можно будет добавлять картинки, стили и скрипты как отдельные файлы.',
        },
      ],
    },
    modal: {
      title: 'Войдите в Vibify',
      emailLabel: 'Email',
      emailPlaceholder: 'you@example.com',
      sendCode: 'Отправить код',
      sending: 'Отправляем код…',
      codeLabel: 'Код',
      codePlaceholder: '000000',
      codeHint: 'Мы отправили 6-значный код на',
      signIn: 'Войти',
      signingIn: 'Входим…',
      back: 'Назад',
      errorSend: 'Не удалось отправить код. Попробуйте ещё раз.',
      errorCode: 'Неверный или устаревший код. Попробуйте ещё раз.',
    },
  },
};

// ─── SVG illustrations ─────────────────────────────────────────────────────

function ResumeIllustration() {
  return (
    <svg width="120" height="120" viewBox="0 0 120 120" fill="none" xmlns="http://www.w3.org/2000/svg">
      {/* Page */}
      <rect x="20" y="10" width="70" height="90" rx="6" fill="#1e1e2e" stroke="#3b3b5c" strokeWidth="1.5" />
      {/* Avatar circle */}
      <circle cx="45" cy="35" r="12" fill="#6366f1" opacity="0.3" />
      <circle cx="45" cy="35" r="7" fill="#6366f1" opacity="0.7" />
      {/* Name line */}
      <rect x="62" y="29" width="20" height="4" rx="2" fill="#6366f1" />
      <rect x="62" y="37" width="14" height="3" rx="1.5" fill="#3b3b5c" />
      {/* Divider */}
      <line x1="28" y1="55" x2="82" y2="55" stroke="#2a2a4a" strokeWidth="1" />
      {/* Content lines */}
      <rect x="28" y="62" width="36" height="3" rx="1.5" fill="#3b3b5c" />
      <rect x="28" y="69" width="50" height="3" rx="1.5" fill="#2a2a4a" />
      <rect x="28" y="76" width="44" height="3" rx="1.5" fill="#2a2a4a" />
      <rect x="28" y="83" width="30" height="3" rx="1.5" fill="#2a2a4a" />
      {/* Sparkles */}
      <path d="M90 15 L92 10 L94 15 L99 17 L94 19 L92 24 L90 19 L85 17 Z" fill="#a78bfa" opacity="0.9" />
      <path d="M100 30 L101 27 L102 30 L105 31 L102 32 L101 35 L100 32 L97 31 Z" fill="#6366f1" opacity="0.7" />
      <circle cx="14" cy="22" r="2" fill="#a78bfa" opacity="0.5" />
    </svg>
  );
}

function WishlistIllustration() {
  return (
    <svg width="120" height="120" viewBox="0 0 120 120" fill="none" xmlns="http://www.w3.org/2000/svg">
      {/* Card */}
      <rect x="15" y="15" width="80" height="90" rx="8" fill="#1e1e2e" stroke="#3b3b5c" strokeWidth="1.5" />
      {/* Gift icon at top */}
      <rect x="44" y="24" width="22" height="18" rx="3" fill="#6366f1" opacity="0.25" stroke="#6366f1" strokeWidth="1" />
      <rect x="43" y="21" width="24" height="5" rx="2" fill="#6366f1" opacity="0.5" />
      <line x1="55" y1="21" x2="55" y2="42" stroke="#6366f1" strokeWidth="1.5" opacity="0.8" />
      {/* Bow */}
      <path d="M52 21 C49 17 44 19 47 22 C50 25 55 21 55 21 C55 21 60 25 63 22 C66 19 61 17 58 21" stroke="#a78bfa" strokeWidth="1.2" fill="none" />
      {/* Checklist items */}
      <rect x="27" y="50" width="12" height="10" rx="3" fill="#6366f1" opacity="0.2" stroke="#6366f1" strokeWidth="1" />
      <path d="M30 55 L33 58 L39 51" stroke="#6366f1" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
      <rect x="45" y="52" width="35" height="3" rx="1.5" fill="#3b3b5c" />
      <rect x="45" y="57" width="25" height="2" rx="1" fill="#2a2a4a" />

      <rect x="27" y="67" width="12" height="10" rx="3" fill="#6366f1" opacity="0.2" stroke="#6366f1" strokeWidth="1" />
      <path d="M30 72 L33 75 L39 68" stroke="#6366f1" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
      <rect x="45" y="69" width="30" height="3" rx="1.5" fill="#3b3b5c" />
      <rect x="45" y="74" width="20" height="2" rx="1" fill="#2a2a4a" />

      <rect x="27" y="84" width="12" height="10" rx="3" fill="#2a2a4a" stroke="#3b3b5c" strokeWidth="1" />
      <rect x="45" y="86" width="32" height="3" rx="1.5" fill="#2a2a4a" />
      <rect x="45" y="91" width="22" height="2" rx="1" fill="#1e1e2e" />
      {/* Stars */}
      <path d="M104 20 L105.5 15 L107 20 L112 21.5 L107 23 L105.5 28 L104 23 L99 21.5 Z" fill="#a78bfa" opacity="0.8" />
      <circle cx="12" cy="50" r="2.5" fill="#6366f1" opacity="0.5" />
      <circle cx="108" cy="60" r="1.5" fill="#a78bfa" opacity="0.4" />
    </svg>
  );
}

function TaxCalculatorIllustration() {
  return (
    <svg width="120" height="120" viewBox="0 0 120 120" fill="none" xmlns="http://www.w3.org/2000/svg">
      {/* Calculator body */}
      <rect x="22" y="12" width="66" height="90" rx="8" fill="#1e1e2e" stroke="#3b3b5c" strokeWidth="1.5" />
      {/* Display */}
      <rect x="30" y="20" width="50" height="22" rx="4" fill="#0f0f1a" stroke="#2a2a4a" strokeWidth="1" />
      <text x="75" y="36" textAnchor="end" fill="#6366f1" fontFamily="monospace" fontSize="13" fontWeight="600">248 500</text>
      <text x="35" y="30" fill="#3b3b5c" fontFamily="monospace" fontSize="8">₽</text>
      {/* Button grid */}
      {[0, 1, 2].map(row =>
        [0, 1, 2, 3].map(col => (
          <rect
            key={`${row}-${col}`}
            x={30 + col * 14}
            y={48 + row * 14}
            width="11"
            height="11"
            rx="3"
            fill={row === 0 && col === 3 ? '#6366f1' : '#262636'}
            opacity={row === 0 && col === 3 ? 0.8 : 1}
          />
        ))
      )}
      {/* Bottom wide button */}
      <rect x="30" y="90" width="25" height="11" rx="3" fill="#262636" />
      <rect x="59" y="90" width="25" height="11" rx="3" fill="#6366f1" opacity="0.7" />
      {/* % sign label */}
      <text x="36" y="98" fill="#888888" fontFamily="monospace" fontSize="8">%</text>
      <text x="65" y="98" fill="#ffffff" fontFamily="monospace" fontSize="8">=</text>
      {/* Decorative chart bars outside */}
      <rect x="96" y="70" width="6" height="25" rx="2" fill="#6366f1" opacity="0.3" />
      <rect x="104" y="60" width="6" height="35" rx="2" fill="#6366f1" opacity="0.5" />
      <rect x="112" y="50" width="6" height="45" rx="2" fill="#a78bfa" opacity="0.4" />
      {/* Sparkle */}
      <path d="M11 30 L12.5 25 L14 30 L19 31.5 L14 33 L12.5 38 L11 33 L6 31.5 Z" fill="#a78bfa" opacity="0.7" />
    </svg>
  );
}

const svgIllustrations = [ResumeIllustration, WishlistIllustration, TaxCalculatorIllustration];

// ─── Component ─────────────────────────────────────────────────────────────

export default function LandingPage() {
  const navigate = useNavigate();
  const [lang, setLang] = useState<Lang>('en');
  const [showModal, setShowModal] = useState(false);

  // Login modal state
  const [loginStep, setLoginStep] = useState<LoginStep>('email');
  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const [loginError, setLoginError] = useState('');
  const [loginLoading, setLoginLoading] = useState(false);

  const tx = translations[lang];

  useEffect(() => {
    let cancelled = false;
    api.getMe()
      .then(() => { if (!cancelled) navigate('/admin'); })
      .catch(() => {});
    return () => { cancelled = true; };
  }, [navigate]);

  // Dismiss modal on Escape key
  useEffect(() => {
    if (!showModal) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') closeModal(); };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [showModal]);

  function openModal() {
    setShowModal(true);
    setLoginStep('email');
    setEmail('');
    setCode('');
    setLoginError('');
  }

  function closeModal() {
    setShowModal(false);
  }

  async function handleEmailSubmit(e: FormEvent) {
    e.preventDefault();
    setLoginError('');
    setLoginLoading(true);
    try {
      await api.requestCode(email);
      setLoginStep('code');
    } catch {
      setLoginError(tx.modal.errorSend);
    } finally {
      setLoginLoading(false);
    }
  }

  async function handleCodeSubmit(e: FormEvent) {
    e.preventDefault();
    setLoginError('');
    setLoginLoading(true);
    try {
      await api.verifyCode(email, code);
      navigate('/admin');
    } catch {
      setLoginError(tx.modal.errorCode);
    } finally {
      setLoginLoading(false);
    }
  }

  return (
    <div style={styles.root}>
      {/* ── Header ── */}
      <header style={styles.header}>
        <span style={styles.logo}>Vibify</span>
        <div style={styles.headerRight}>
          <div style={styles.langToggle}>
            <button
              style={{ ...styles.langBtn, ...(lang === 'en' ? styles.langBtnActive : {}) }}
              onClick={() => setLang('en')}
            >
              EN
            </button>
            <button
              style={{ ...styles.langBtn, ...(lang === 'ru' ? styles.langBtnActive : {}) }}
              onClick={() => setLang('ru')}
            >
              RU
            </button>
          </div>
          <button style={styles.signInBtn} onClick={openModal}>
            {tx.nav.signIn}
          </button>
        </div>
      </header>

      {/* ── Hero ── */}
      <section style={styles.hero}>
        <span style={styles.heroBadge}>{tx.hero.badge}</span>
        <h1 style={styles.heroHeadline}>
          {tx.hero.headline.split('\n').map((line, i, arr) => (
            <span key={i}>
              {line}
              {i < arr.length - 1 && <br />}
            </span>
          ))}
        </h1>
        <p style={styles.heroSub}>{tx.hero.sub}</p>
        <button style={styles.heroCta} onClick={openModal}>
          {tx.hero.cta}
        </button>
      </section>

      {/* ── Use Cases ── */}
      <section style={styles.section}>
        <div style={styles.sectionHeader}>
          <h2 style={styles.sectionHeading}>{tx.usecases.heading}</h2>
          <p style={styles.sectionSub}>{tx.usecases.sub}</p>
        </div>
        <div style={styles.cardGrid}>
          {tx.usecases.items.map((item, i) => {
            const Illustration = svgIllustrations[i];
            return (
              <div key={i} style={styles.usecaseCard}>
                <div style={styles.illustrationWrap}>
                  <Illustration />
                </div>
                <h3 style={styles.usecaseTitle}>{item.title}</h3>
                <p style={styles.usecaseDesc}>{item.desc}</p>
              </div>
            );
          })}
        </div>
      </section>

      {/* ── How it works ── */}
      <section style={styles.section}>
        <div style={styles.sectionHeader}>
          <h2 style={styles.sectionHeading}>{tx.howitworks.heading}</h2>
        </div>
        <div style={styles.stepsContainer}>
          {tx.howitworks.steps.map((step, i) => (
            <div key={i} style={styles.step}>
              <div style={styles.stepNumWrap}>
                <span style={styles.stepNum}>{step.num}</span>
                {i < tx.howitworks.steps.length - 1 && <div style={styles.stepLine} />}
              </div>
              <div style={styles.stepBody}>
                <h3 style={styles.stepTitle}>{step.title}</h3>
                <p style={styles.stepDesc}>{step.desc}</p>
                {step.tools && (
                  <div style={styles.toolsBlock}>
                    {step.tools.map(tool => (
                      <div key={tool.name} style={styles.toolRow}>
                        <code style={styles.toolCode}>{tool.name}</code>
                        <span style={styles.toolRowDesc}>{tool.desc}</span>
                      </div>
                    ))}
                  </div>
                )}
                {step.clients && (
                  <p style={styles.stepClients}>{step.clients}</p>
                )}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* ── Status ── */}
      <section style={styles.section}>
        <div style={styles.statusCard}>
          <div style={styles.statusTop}>
            <h2 style={styles.sectionHeading}>{tx.status.heading}</h2>
            <span style={styles.betaBadge}>{tx.status.badge}</span>
          </div>
          <p style={styles.statusDesc}>{tx.status.desc}</p>
        </div>
      </section>

      {/* ── Roadmap ── */}
      <section style={{ ...styles.section, ...styles.roadmapSection }}>
        <div style={styles.sectionHeader}>
          <h2 style={styles.sectionHeading}>{tx.roadmap.heading}</h2>
        </div>
        <div style={styles.roadmapGrid}>
          {tx.roadmap.items.map((item, i) => (
            <div key={i} style={styles.roadmapCard}>
              <div style={styles.roadmapDot} />
              <div>
                <h3 style={styles.roadmapTitle}>{item.title}</h3>
                <p style={styles.roadmapDesc}>{item.desc}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* ── Footer ── */}
      <footer style={styles.footer}>
        <span style={styles.footerText}>© {new Date().getFullYear()} Vibify</span>
      </footer>

      {/* ── Login Modal ── */}
      {showModal && (
        <div style={styles.overlay} onClick={closeModal}>
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="modal-title"
            style={styles.modal}
            onClick={e => e.stopPropagation()}
          >
            <button style={styles.closeBtn} onClick={closeModal} aria-label="Close">
              ✕
            </button>
            <h2 id="modal-title" style={styles.modalTitle}>{tx.modal.title}</h2>

            {loginStep === 'email' && (
              <form onSubmit={handleEmailSubmit} style={styles.form}>
                <div style={styles.field}>
                  <label style={styles.label}>{tx.modal.emailLabel}</label>
                  <input
                    type="email"
                    value={email}
                    onChange={e => setEmail(e.target.value)}
                    style={styles.input}
                    placeholder={tx.modal.emailPlaceholder}
                    required
                    autoFocus
                  />
                </div>
                {loginError && <p style={styles.error}>{loginError}</p>}
                <button
                  type="submit"
                  style={{ ...styles.submitBtn, ...(loginLoading ? styles.submitBtnDisabled : {}) }}
                  disabled={loginLoading}
                >
                  {loginLoading ? tx.modal.sending : tx.modal.sendCode}
                </button>
              </form>
            )}

            {loginStep === 'code' && (
              <form onSubmit={handleCodeSubmit} style={styles.form}>
                <p style={styles.hint}>
                  {tx.modal.codeHint} <strong style={styles.emailHighlight}>{email}</strong>.
                </p>
                <div style={styles.field}>
                  <label style={styles.label}>{tx.modal.codeLabel}</label>
                  <input
                    type="text"
                    value={code}
                    onChange={e => setCode(e.target.value)}
                    style={styles.input}
                    placeholder={tx.modal.codePlaceholder}
                    maxLength={6}
                    pattern="[0-9]{6}"
                    inputMode="numeric"
                    required
                    autoFocus
                  />
                </div>
                {loginError && <p style={styles.error}>{loginError}</p>}
                <button
                  type="submit"
                  style={{ ...styles.submitBtn, ...(loginLoading ? styles.submitBtnDisabled : {}) }}
                  disabled={loginLoading}
                >
                  {loginLoading ? tx.modal.signingIn : tx.modal.signIn}
                </button>
                <button
                  type="button"
                  onClick={() => { setLoginStep('email'); setCode(''); setLoginError(''); }}
                  style={styles.backLink}
                >
                  {tx.modal.back}
                </button>
              </form>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

// ─── Styles ────────────────────────────────────────────────────────────────

const styles: Record<string, React.CSSProperties> = {
  root: {
    minHeight: '100vh',
    backgroundColor: '#0f0f0f',
    color: '#ffffff',
    fontFamily: 'system-ui, -apple-system, sans-serif',
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
  },

  // Header
  header: {
    width: '100%',
    maxWidth: '1000px',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: '20px 32px',
    boxSizing: 'border-box',
  },
  logo: {
    fontSize: '22px',
    fontWeight: 700,
    letterSpacing: '-0.5px',
    color: '#ffffff',
  },
  headerRight: {
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
  },
  langToggle: {
    display: 'flex',
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    overflow: 'hidden',
  },
  langBtn: {
    background: 'transparent',
    border: 'none',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '12px',
    fontWeight: 600,
    padding: '6px 12px',
    letterSpacing: '0.5px',
    transition: 'color 0.15s',
  },
  langBtnActive: {
    backgroundColor: '#2a2a2a',
    color: '#ffffff',
  },
  signInBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '8px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '14px',
    fontWeight: 500,
    padding: '8px 20px',
  },

  // Hero
  hero: {
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
    textAlign: 'center',
    padding: '72px 32px 80px',
    maxWidth: '700px',
    gap: '20px',
  },
  heroBadge: {
    backgroundColor: '#1a1a2e',
    border: '1px solid #6366f1',
    borderRadius: '100px',
    color: '#a78bfa',
    fontSize: '12px',
    fontWeight: 600,
    letterSpacing: '0.5px',
    padding: '5px 14px',
    textTransform: 'uppercase',
  },
  heroHeadline: {
    fontSize: '56px',
    fontWeight: 800,
    letterSpacing: '-1.5px',
    lineHeight: 1.1,
    margin: 0,
    background: 'linear-gradient(135deg, #ffffff 0%, #a78bfa 100%)',
    WebkitBackgroundClip: 'text',
    WebkitTextFillColor: 'transparent',
    backgroundClip: 'text',
  },
  heroSub: {
    color: '#888888',
    fontSize: '17px',
    lineHeight: 1.65,
    margin: 0,
    maxWidth: '540px',
  },
  heroCta: {
    backgroundColor: '#6366f1',
    border: 'none',
    borderRadius: '10px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '16px',
    fontWeight: 600,
    marginTop: '8px',
    padding: '14px 36px',
  },

  // Shared section
  section: {
    width: '100%',
    maxWidth: '1000px',
    padding: '24px 32px 64px',
    boxSizing: 'border-box',
  },
  sectionHeader: {
    marginBottom: '40px',
  },
  sectionHeading: {
    fontSize: '28px',
    fontWeight: 700,
    letterSpacing: '-0.5px',
    margin: '0 0 10px 0',
  },
  sectionSub: {
    color: '#888888',
    fontSize: '15px',
    lineHeight: 1.6,
    margin: 0,
  },

  // Use Case cards
  cardGrid: {
    display: 'grid',
    gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))',
    gap: '20px',
  },
  usecaseCard: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '12px',
    padding: '28px 24px',
    display: 'flex',
    flexDirection: 'column',
    gap: '16px',
  },
  illustrationWrap: {
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    height: '130px',
    backgroundColor: '#0f0f18',
    borderRadius: '8px',
    border: '1px solid #1e1e2e',
  },
  usecaseTitle: {
    fontSize: '17px',
    fontWeight: 600,
    margin: 0,
    letterSpacing: '-0.3px',
  },
  usecaseDesc: {
    color: '#888888',
    fontSize: '14px',
    lineHeight: 1.6,
    margin: 0,
  },

  // Status
  statusCard: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '12px',
    padding: '32px',
    display: 'flex',
    flexDirection: 'column',
    gap: '14px',
  },
  statusTop: {
    display: 'flex',
    alignItems: 'center',
    gap: '14px',
  },
  betaBadge: {
    backgroundColor: '#1a1a2e',
    border: '1px solid #6366f1',
    borderRadius: '6px',
    color: '#6366f1',
    fontSize: '11px',
    fontWeight: 700,
    letterSpacing: '1px',
    padding: '4px 10px',
    textTransform: 'uppercase',
  },
  statusDesc: {
    color: '#888888',
    fontSize: '15px',
    lineHeight: 1.65,
    margin: 0,
  },

  // Roadmap
  roadmapSection: {
    paddingBottom: '80px',
  },
  roadmapGrid: {
    display: 'grid',
    gridTemplateColumns: 'repeat(2, 1fr)',
    gap: '16px',
  },
  roadmapCard: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '10px',
    padding: '20px 24px',
    display: 'flex',
    gap: '16px',
    alignItems: 'flex-start',
  },
  roadmapDot: {
    width: '8px',
    height: '8px',
    borderRadius: '50%',
    backgroundColor: '#6366f1',
    marginTop: '6px',
    flexShrink: 0,
  },
  roadmapTitle: {
    fontSize: '15px',
    fontWeight: 600,
    margin: '0 0 6px 0',
  },
  roadmapDesc: {
    color: '#888888',
    fontSize: '13px',
    lineHeight: 1.6,
    margin: 0,
  },

  // Footer
  footer: {
    borderTop: '1px solid #1a1a1a',
    padding: '24px 32px',
    width: '100%',
    boxSizing: 'border-box',
    textAlign: 'center',
  },
  footerText: {
    color: '#444444',
    fontSize: '13px',
  },

  // Modal
  overlay: {
    position: 'fixed',
    inset: 0,
    backgroundColor: 'rgba(0, 0, 0, 0.7)',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    zIndex: 100,
    padding: '16px',
    backdropFilter: 'blur(4px)',
  },
  modal: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '14px',
    padding: '40px',
    width: '100%',
    maxWidth: '400px',
    position: 'relative',
  },
  closeBtn: {
    position: 'absolute',
    top: '16px',
    right: '16px',
    background: 'none',
    border: 'none',
    color: '#555555',
    cursor: 'pointer',
    fontSize: '16px',
    padding: '4px 8px',
  },
  modalTitle: {
    color: '#ffffff',
    fontSize: '20px',
    fontWeight: 700,
    letterSpacing: '-0.3px',
    margin: '0 0 28px 0',
  },
  form: {
    display: 'flex',
    flexDirection: 'column',
    gap: '18px',
  },
  field: {
    display: 'flex',
    flexDirection: 'column',
    gap: '8px',
  },
  label: {
    color: '#cccccc',
    fontSize: '14px',
    fontWeight: 500,
  },
  input: {
    backgroundColor: '#262626',
    border: '1px solid #333333',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '15px',
    outline: 'none',
    padding: '10px 14px',
  },
  error: {
    color: '#f87171',
    fontSize: '13px',
    margin: 0,
  },
  submitBtn: {
    backgroundColor: '#6366f1',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '15px',
    fontWeight: 600,
    marginTop: '4px',
    padding: '12px',
  },
  hint: {
    color: '#888888',
    fontSize: '14px',
    lineHeight: 1.6,
    margin: 0,
  },
  emailHighlight: {
    color: '#cccccc',
  },
  backLink: {
    background: 'none',
    border: 'none',
    color: '#6366f1',
    cursor: 'pointer',
    fontSize: '14px',
    padding: 0,
    textAlign: 'left',
  },
  submitBtnDisabled: {
    opacity: 0.6,
    cursor: 'not-allowed',
  },

  // How it works
  stepsContainer: {
    display: 'flex',
    flexDirection: 'column',
    gap: '0',
  },
  step: {
    display: 'flex',
    gap: '20px',
    alignItems: 'flex-start',
  },
  stepNumWrap: {
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
    flexShrink: 0,
    width: '36px',
  },
  stepNum: {
    backgroundColor: '#6366f1',
    borderRadius: '50%',
    color: '#ffffff',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontSize: '14px',
    fontWeight: 700,
    height: '36px',
    width: '36px',
    flexShrink: 0,
  },
  stepLine: {
    width: '2px',
    flexGrow: 1,
    minHeight: '24px',
    backgroundColor: '#2a2a2a',
    margin: '4px 0',
  },
  stepBody: {
    paddingBottom: '36px',
    flex: 1,
  },
  stepTitle: {
    fontSize: '17px',
    fontWeight: 600,
    margin: '6px 0 8px 0',
    letterSpacing: '-0.2px',
  },
  stepDesc: {
    color: '#888888',
    fontSize: '14px',
    lineHeight: 1.65,
    margin: 0,
  },
  toolsBlock: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    display: 'flex',
    flexDirection: 'column',
    gap: '0',
    marginTop: '12px',
    overflow: 'hidden',
  },
  toolRow: {
    alignItems: 'center',
    borderBottom: '1px solid #2a2a2a',
    display: 'flex',
    flexWrap: 'wrap' as const,
    gap: '8px',
    padding: '10px 14px',
  },
  toolCode: {
    backgroundColor: '#262626',
    borderRadius: '4px',
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '13px',
    padding: '2px 7px',
    flexShrink: 0,
  },
  toolRowDesc: {
    color: '#888888',
    fontSize: '13px',
  },
  stepClients: {
    color: '#555555',
    fontSize: '13px',
    lineHeight: 1.6,
    margin: '10px 0 0 0',
  },
};
