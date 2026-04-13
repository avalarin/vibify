import { useState, useEffect, FormEvent } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api/client';

type Step = 'email' | 'code';

export default function InvitePage() {
  const { token } = useParams<{ token: string }>();
  const navigate = useNavigate();

  const [inviteError, setInviteError] = useState('');
  const [inviteValid, setInviteValid] = useState(false);

  const [step, setStep] = useState<Step>('email');
  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!token) {
      setInviteError('Invalid invite link.');
      return;
    }
    api.validateInvite(token)
      .then(() => setInviteValid(true))
      .catch(() => setInviteError('This invite link is invalid or has already been used.'));
  }, [token]);

  async function handleEmailSubmit(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    setError('');
    setLoading(true);
    try {
      await api.requestInviteCode(token, email);
      setStep('code');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to send code.');
    } finally {
      setLoading(false);
    }
  }

  async function handleCodeSubmit(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    setError('');
    setLoading(true);
    try {
      await api.verifyInviteCode(token, email, code);
      navigate('/admin');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Invalid or expired code.');
    } finally {
      setLoading(false);
    }
  }

  if (inviteError) {
    return (
      <div style={styles.root}>
        <div style={styles.card}>
          <h1 style={styles.title}>Vibify</h1>
          <p style={styles.error}>{inviteError}</p>
        </div>
      </div>
    );
  }

  if (!inviteValid) {
    return (
      <div style={styles.root}>
        <div style={styles.card}>
          <h1 style={styles.title}>Vibify</h1>
          <p style={styles.hint}>Validating invite...</p>
        </div>
      </div>
    );
  }

  return (
    <div style={styles.root}>
      <div style={styles.card}>
        <h1 style={styles.title}>Vibify</h1>
        <p style={styles.subtitle}>Create your account</p>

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
              {loading ? 'Creating account...' : 'Create account'}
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
    margin: '0 0 32px 0',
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
