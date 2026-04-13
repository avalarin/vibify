import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { api, AdminMe, InviteCreated } from '../api/client';

export default function AdminPage() {
  const navigate = useNavigate();
  const [me, setMe] = useState<AdminMe | null>(null);
  const [copied, setCopied] = useState<string | null>(null);
  const [invite, setInvite] = useState<InviteCreated | null>(null);
  const [inviteLoading, setInviteLoading] = useState(false);

  useEffect(() => {
    api.getMe().then(setMe).catch(() => navigate('/login'));
  }, [navigate]);

  async function handleLogout() {
    await api.logout();
    navigate('/login');
  }

  function copyToClipboard(text: string, key: string) {
    navigator.clipboard.writeText(text).then(() => {
      setCopied(key);
      setTimeout(() => setCopied(null), 2000);
    });
  }

  async function handleCreateInvite() {
    setInviteLoading(true);
    try {
      const created = await api.createInvite();
      setInvite(created);
    } finally {
      setInviteLoading(false);
    }
  }

  if (!me) {
    return (
      <div style={styles.loading}>
        <span style={styles.loadingText}>Loading...</span>
      </div>
    );
  }

  const configJson = JSON.stringify(
    {
      mcpServers: {
        vibify: {
          url: me.mcp_url,
        },
      },
    },
    null,
    2
  );

  return (
    <div style={styles.root}>
      <header style={styles.header}>
        <h1 style={styles.logo}>Vibify</h1>
        <div style={styles.headerRight}>
          <span style={styles.headerEmail}>{me.email}</span>
          <button onClick={handleLogout} style={styles.logoutBtn}>
            Logout
          </button>
        </div>
      </header>

      <main style={styles.main}>
        <section style={styles.section}>
          <h2 style={styles.sectionTitle}>Your MCP Server URL</h2>
          <p style={styles.sectionDesc}>
            Use this URL to connect Claude Desktop to your Vibify instance.
          </p>
          <div style={styles.inputRow}>
            <input
              type="text"
              readOnly
              value={me.mcp_url}
              style={styles.readonlyInput}
              onFocus={e => e.target.select()}
            />
            <button
              onClick={() => copyToClipboard(me.mcp_url, 'url')}
              style={styles.copyBtn}
            >
              {copied === 'url' ? 'Copied!' : 'Copy'}
            </button>
          </div>
        </section>

        <section style={styles.section}>
          <h2 style={styles.sectionTitle}>Setup Instructions</h2>
          <p style={styles.sectionDesc}>
            Add the following to your Claude Desktop configuration file (
            <code style={styles.code}>claude_desktop_config.json</code>):
          </p>
          <div style={styles.codeBlock}>
            <pre style={styles.pre}>{configJson}</pre>
          </div>
          <button
            onClick={() => copyToClipboard(configJson, 'config')}
            style={{ ...styles.copyBtn, marginTop: '12px' }}
          >
            {copied === 'config' ? 'Copied!' : 'Copy config'}
          </button>
        </section>

        <section style={styles.section}>
          <h2 style={styles.sectionTitle}>Available MCP Tools</h2>
          <ul style={styles.toolList}>
            <li style={styles.toolItem}>
              <strong style={styles.toolName}>publish_page</strong>
              <span style={styles.toolDesc}>
                Publish or update a static HTML page. Provide a project name, HTML content, and optional filename.
              </span>
            </li>
            <li style={styles.toolItem}>
              <strong style={styles.toolName}>list_pages</strong>
              <span style={styles.toolDesc}>
                List all published pages with their public URLs.
              </span>
            </li>
          </ul>
        </section>

        <section style={styles.section}>
          <h2 style={styles.sectionTitle}>Invites</h2>
          <p style={styles.sectionDesc}>
            Generate an invite link to let someone create a Vibify account.
          </p>
          <div>
            <button
              onClick={handleCreateInvite}
              style={styles.copyBtn}
              disabled={inviteLoading}
            >
              {inviteLoading ? 'Creating...' : 'Create invite link'}
            </button>
          </div>
          {invite && (
            <div style={styles.inputRow}>
              <input
                type="text"
                readOnly
                value={invite.url}
                style={styles.readonlyInput}
                onFocus={e => e.target.select()}
              />
              <button
                onClick={() => copyToClipboard(invite.url, 'invite')}
                style={styles.copyBtn}
              >
                {copied === 'invite' ? 'Copied!' : 'Copy'}
              </button>
            </div>
          )}
        </section>
      </main>
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  root: {
    minHeight: '100vh',
    backgroundColor: '#0f0f0f',
    fontFamily: 'system-ui, -apple-system, sans-serif',
    color: '#ffffff',
  },
  loading: {
    minHeight: '100vh',
    backgroundColor: '#0f0f0f',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  loadingText: {
    color: '#888888',
    fontSize: '16px',
  },
  header: {
    backgroundColor: '#1a1a1a',
    borderBottom: '1px solid #2a2a2a',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: '0 32px',
    height: '64px',
  },
  logo: {
    color: '#ffffff',
    fontSize: '22px',
    fontWeight: 700,
    margin: 0,
    letterSpacing: '-0.5px',
  },
  headerRight: {
    display: 'flex',
    alignItems: 'center',
    gap: '16px',
  },
  headerEmail: {
    color: '#888888',
    fontSize: '14px',
  },
  logoutBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '8px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '14px',
    padding: '8px 16px',
  },
  main: {
    maxWidth: '720px',
    margin: '0 auto',
    padding: '48px 24px',
    display: 'flex',
    flexDirection: 'column',
    gap: '40px',
  },
  section: {
    display: 'flex',
    flexDirection: 'column',
    gap: '16px',
  },
  sectionTitle: {
    color: '#ffffff',
    fontSize: '18px',
    fontWeight: 600,
    margin: 0,
  },
  sectionDesc: {
    color: '#888888',
    fontSize: '14px',
    margin: 0,
    lineHeight: 1.6,
  },
  inputRow: {
    display: 'flex',
    gap: '12px',
  },
  readonlyInput: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    flex: 1,
    fontSize: '14px',
    fontFamily: 'monospace',
    outline: 'none',
    padding: '10px 14px',
  },
  copyBtn: {
    backgroundColor: '#6366f1',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '14px',
    fontWeight: 500,
    padding: '10px 20px',
    whiteSpace: 'nowrap',
  },
  codeBlock: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    overflow: 'auto',
    padding: '20px',
  },
  pre: {
    color: '#e2e8f0',
    fontFamily: 'monospace',
    fontSize: '14px',
    margin: 0,
    whiteSpace: 'pre',
  },
  code: {
    backgroundColor: '#262626',
    borderRadius: '4px',
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '13px',
    padding: '2px 6px',
  },
  toolList: {
    listStyle: 'none',
    margin: 0,
    padding: 0,
    display: 'flex',
    flexDirection: 'column',
    gap: '12px',
  },
  toolItem: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    display: 'flex',
    flexDirection: 'column',
    gap: '4px',
    padding: '16px',
  },
  toolName: {
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '14px',
  },
  toolDesc: {
    color: '#888888',
    fontSize: '13px',
  },
};
