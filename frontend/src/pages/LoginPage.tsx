import { useState, FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';

type Step = 'email' | 'code';

export default function LoginPage() {
  const navigate = useNavigate();
  const [step, setStep] = useState<Step>('email');
  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleEmailSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.requestCode(email);
      setStep('code');
    } catch {
      setError('Failed to send code. Please try again.');
    } finally {
      setLoading(false);
    }
  }

  async function handleCodeSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.verifyCode(email, code);
      navigate('/admin');
    } catch {
      setError('Invalid or expired code. Please try again.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div style={styles.root}>
      <div style={styles.card}>
        <h1 style={styles.title}>Vibify</h1>
        <p style={styles.subtitle}>Sign in to your account</p>
        <p style={styles.inviteNote}>Access is invite-only for now. Enter your email and we'll send you a login code.</p>

        {step === 'email' && (
          <form onSubmit={handleEmailSubmit} style={styles.form}>
            <div style={styles.field}>
              <label style={styles.label}>Email</label>
              <input
                type="email"
                value={email}
                onChange={e => setEmail(e.target.value)}
                style={styles.input}
                placeholder="you@example.com"
                required
                autoFocus
              />
              <span style={styles.fieldHint}>We'll send a one-time login code to this address.</span>
            </div>
            {error && <p style={styles.error}>{error}</p>}
            <button type="submit" style={styles.button} disabled={loading}>
              {loading ? 'Sending code...' : 'Send code'}
            </button>
          </form>
        )}

        {step === 'code' && (
          <form onSubmit={handleCodeSubmit} style={styles.form}>
            <p style={styles.hint}>
              We sent a 6-digit code to <strong style={styles.emailHighlight}>{email}</strong>.
            </p>
            <div style={styles.field}>
              <label style={styles.label}>Code</label>
              <input
                type="text"
                value={code}
                onChange={e => setCode(e.target.value)}
                style={styles.input}
                placeholder="000000"
                maxLength={6}
                pattern="[0-9]{6}"
                inputMode="numeric"
                required
                autoFocus
              />
            </div>
            {error && <p style={styles.error}>{error}</p>}
            <button type="submit" style={styles.button} disabled={loading}>
              {loading ? 'Signing in...' : 'Sign in'}
            </button>
            <button
              type="button"
              onClick={() => { setStep('email'); setCode(''); setError(''); }}
              style={styles.backLink}
            >
              Back
            </button>
          </form>
        )}
      </div>
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  root: {
    minHeight: '100vh',
    backgroundColor: '#0f0f0f',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontFamily: 'system-ui, -apple-system, sans-serif',
    padding: '16px',
  },
  card: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '12px',
    padding: '40px',
    width: '100%',
    maxWidth: '400px',
  },
  title: {
    color: '#ffffff',
    fontSize: '28px',
    fontWeight: 700,
    margin: '0 0 8px 0',
    letterSpacing: '-0.5px',
  },
  subtitle: {
    color: '#888888',
    fontSize: '14px',
    margin: '0 0 8px 0',
  },
  inviteNote: {
    color: '#666666',
    fontSize: '13px',
    lineHeight: 1.5,
    margin: '0 0 24px 0',
  },
  fieldHint: {
    color: '#666666',
    fontSize: '12px',
    lineHeight: 1.4,
  },
  form: {
    display: 'flex',
    flexDirection: 'column',
    gap: '20px',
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
    padding: '10px 14px',
    outline: 'none',
    transition: 'border-color 0.15s',
  },
  error: {
    color: '#f87171',
    fontSize: '14px',
    margin: 0,
  },
  button: {
    backgroundColor: '#6366f1',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '15px',
    fontWeight: 600,
    padding: '12px',
    marginTop: '4px',
    transition: 'background-color 0.15s',
  },
  hint: {
    color: '#888888',
    fontSize: '14px',
    margin: 0,
    lineHeight: 1.6,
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
};
