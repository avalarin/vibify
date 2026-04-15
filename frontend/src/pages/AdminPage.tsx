import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { api, AdminMe, InviteCreated, UserApi, CreateApiRequest, DataTable } from '../api/client';

type ApiFormState = {
  name: string;
  description: string;
  method: string;
  url: string;
  headers: Array<{ key: string; value: string }>;
};

const emptyForm = (): ApiFormState => ({
  name: '',
  description: '',
  method: 'GET',
  url: '',
  headers: [],
});

function apiToForm(a: UserApi): ApiFormState {
  return {
    name: a.name,
    description: a.description,
    method: a.method,
    url: a.url,
    headers: Object.entries(a.headers).map(([key, value]) => ({ key, value })),
  };
}

function formToRequest(f: ApiFormState): CreateApiRequest {
  const headers: Record<string, string> = {};
  for (const h of f.headers) {
    if (h.key.trim()) headers[h.key.trim()] = h.value;
  }
  return {
    name: f.name,
    description: f.description,
    method: f.method,
    url: f.url,
    headers,
  };
}

export default function AdminPage() {
  const navigate = useNavigate();
  const [me, setMe] = useState<AdminMe | null>(null);
  const [apis, setApis] = useState<UserApi[]>([]);
  const [apisLoading, setApisLoading] = useState(true);
  const [showSetup, setShowSetup] = useState(false);
  const [showInvite, setShowInvite] = useState(false);
  const [showApiModal, setShowApiModal] = useState(false);
  const [editingApi, setEditingApi] = useState<UserApi | null>(null);
  const [apiForm, setApiForm] = useState<ApiFormState>(emptyForm());
  const [apiFormLoading, setApiFormLoading] = useState(false);
  const [apiFormError, setApiFormError] = useState<string | null>(null);
  const [copied, setCopied] = useState<string | null>(null);
  const [invite, setInvite] = useState<InviteCreated | null>(null);
  const [inviteLoading, setInviteLoading] = useState(false);

  // Tables state
  const [tables, setTables] = useState<DataTable[]>([]);
  const [tablesLoading, setTablesLoading] = useState(false);

  // Table form modal
  const [showTableModal, setShowTableModal] = useState(false);
  const [editingTable, setEditingTable] = useState<DataTable | null>(null);
  const [tableForm, setTableForm] = useState({ name: '', description: '' });
  const [tableFormLoading, setTableFormLoading] = useState(false);
  const [tableFormError, setTableFormError] = useState<string | null>(null);

  // Column form (inside table modal)
  const [columnForm, setColumnForm] = useState({ name: '', type: 'text' as string });
  const [columnFormLoading, setColumnFormLoading] = useState(false);
  const [columnFormError, setColumnFormError] = useState<string | null>(null);

  useEffect(() => {
    api.getMe().then(setMe).catch(() => navigate('/login'));
  }, [navigate]);

  useEffect(() => {
    if (!me) return;
    setApisLoading(true);
    api.listApis()
      .then(setApis)
      .catch(() => setApis([]))
      .finally(() => setApisLoading(false));
    setTablesLoading(true);
    api.listTables()
      .then(setTables)
      .catch(() => setTables([]))
      .finally(() => setTablesLoading(false));
  }, [me]);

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

  function openAddApi() {
    setEditingApi(null);
    setApiForm(emptyForm());
    setShowApiModal(true);
  }

  function openEditApi(a: UserApi) {
    setEditingApi(a);
    setApiForm(apiToForm(a));
    setShowApiModal(true);
  }

  function closeApiModal() {
    setShowApiModal(false);
    setEditingApi(null);
    setApiFormError(null);
  }

  async function handleSaveApi() {
    setApiFormLoading(true);
    setApiFormError(null);
    try {
      const req = formToRequest(apiForm);
      if (editingApi) {
        const updated = await api.updateApi(editingApi.id, req);
        setApis(prev => prev.map(a => a.id === updated.id ? updated : a));
      } else {
        const created = await api.createApi(req);
        setApis(prev => [...prev, created]);
      }
      closeApiModal();
    } catch (err) {
      setApiFormError(err instanceof Error ? err.message : 'Failed to save API');
    } finally {
      setApiFormLoading(false);
    }
  }

  async function handleDeleteApi(id: string) {
    if (!window.confirm('Delete this API? This cannot be undone.')) return;
    try {
      await api.deleteApi(id);
      setApis(prev => prev.filter(a => a.id !== id));
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete API');
    }
  }

  function updateFormHeader(idx: number, field: 'key' | 'value', val: string) {
    setApiForm(prev => {
      const headers = prev.headers.map((h, i) =>
        i === idx ? { ...h, [field]: val } : h
      );
      return { ...prev, headers };
    });
  }

  function addFormHeader() {
    setApiForm(prev => ({ ...prev, headers: [...prev.headers, { key: '', value: '' }] }));
  }

  function removeFormHeader(idx: number) {
    setApiForm(prev => ({ ...prev, headers: prev.headers.filter((_, i) => i !== idx) }));
  }

  const typeLabels: Record<string, string> = {
    text: 'Text',
    number: 'Number',
    decimal: 'Decimal',
    date: 'Date',
  };

  function openAddTable() {
    setEditingTable(null);
    setTableForm({ name: '', description: '' });
    setTableFormError(null);
    setColumnForm({ name: '', type: 'text' });
    setColumnFormError(null);
    setShowTableModal(true);
  }

  function openEditTable(t: DataTable) {
    setEditingTable(t);
    setTableForm({ name: t.name, description: t.description });
    setTableFormError(null);
    setColumnForm({ name: '', type: 'text' });
    setColumnFormError(null);
    setShowTableModal(true);
  }

  function closeTableModal() {
    setShowTableModal(false);
    setEditingTable(null);
    setTableFormError(null);
    setColumnFormError(null);
  }

  async function handleSaveTable() {
    setTableFormLoading(true);
    setTableFormError(null);
    try {
      if (editingTable) {
        const updated = await api.updateTable(editingTable.id, {
          name: tableForm.name,
          description: tableForm.description,
        });
        setTables(prev => prev.map(t => t.id === updated.id ? updated : t));
      } else {
        const created = await api.createTable({
          name: tableForm.name,
          description: tableForm.description,
          columns: [],
        });
        setTables(prev => [...prev, created]);
      }
      closeTableModal();
    } catch (err) {
      setTableFormError(err instanceof Error ? err.message : 'Failed to save table');
    } finally {
      setTableFormLoading(false);
    }
  }

  async function handleDeleteTable(id: string) {
    if (!window.confirm('Delete this table? This cannot be undone.')) return;
    try {
      await api.deleteTable(id);
      setTables(prev => prev.filter(t => t.id !== id));
      closeTableModal();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete table');
    }
  }

  async function refreshEditingTable(tableId: string) {
    const fresh = await api.listTables();
    setTables(fresh);
    const found = fresh.find(t => t.id === tableId);
    if (found) setEditingTable(found);
  }

  async function handleAddColumn() {
    if (!editingTable) return;
    setColumnFormLoading(true);
    setColumnFormError(null);
    try {
      await api.addColumn(editingTable.id, { name: columnForm.name, type: columnForm.type });
      setColumnForm({ name: '', type: 'text' });
      await refreshEditingTable(editingTable.id);
    } catch (err) {
      setColumnFormError(err instanceof Error ? err.message : 'Failed to add column');
    } finally {
      setColumnFormLoading(false);
    }
  }

  async function handleDropColumn(colName: string) {
    if (!editingTable) return;
    if (!window.confirm(`Delete column "${colName}"? This cannot be undone.`)) return;
    try {
      await api.dropColumn(editingTable.id, colName);
      await refreshEditingTable(editingTable.id);
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete column');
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
      {/* Header */}
      <header style={styles.header}>
        <h1 style={styles.logo}>Vibify</h1>
        <div style={styles.headerRight}>
          <button onClick={() => setShowSetup(true)} style={styles.headerBtn}>
            Setup
          </button>
          <button onClick={() => setShowInvite(true)} style={styles.headerBtn}>
            Invite
          </button>
          <span style={styles.headerEmail}>{me.email}</span>
          <button onClick={handleLogout} style={styles.logoutBtn}>
            Logout
          </button>
        </div>
      </header>

      {/* Body: two-column layout */}
      <div style={styles.body}>
        {/* Left panel: API list */}
        <div style={styles.leftPanel}>
          <div style={styles.panelHeader}>
            <span style={styles.panelTitle}>YOUR APIS</span>
          </div>

          {apisLoading ? (
            <p style={styles.mutedText}>Loading...</p>
          ) : apis.length === 0 ? (
            <p style={styles.mutedText}>No APIs yet</p>
          ) : (
            <div style={styles.apiList}>
              {apis.map(a => (
                <div key={a.id} style={styles.apiCard}>
                  <div style={styles.apiCardTop}>
                    <span style={styles.apiName}>{a.name}</span>
                    <span style={styles.methodBadge}>{a.method}</span>
                  </div>
                  {a.description && (
                    <p style={styles.apiDesc}>{a.description}</p>
                  )}
                  <div style={styles.apiCardActions}>
                    <button onClick={() => openEditApi(a)} style={styles.smallBtn}>
                      Edit
                    </button>
                    <button onClick={() => handleDeleteApi(a.id)} style={styles.smallBtnDanger}>
                      Delete
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}

          <button onClick={openAddApi} style={styles.addApiBtn}>
            + Add API
          </button>

          {/* Tables section */}
          <div style={styles.sectionDivider} />

          <div style={styles.panelSectionHeader}>
            <span style={styles.panelTitle}>TABLES</span>
            <button onClick={openAddTable} style={styles.addSectionBtn}>
              + Add Table
            </button>
          </div>

          {tablesLoading ? (
            <p style={styles.mutedText}>Loading...</p>
          ) : tables.length === 0 ? (
            <p style={styles.mutedText}>No tables yet</p>
          ) : (
            <div style={styles.apiList}>
              {tables.map(t => (
                <div key={t.id} style={styles.apiCard}>
                  <div style={styles.apiCardTop}>
                    <span style={styles.apiName}>{t.name}</span>
                    <span style={styles.methodBadge}>{t.columns.length} col{t.columns.length !== 1 ? 's' : ''}</span>
                  </div>
                  {t.description && (
                    <p style={styles.apiDesc}>{t.description}</p>
                  )}
                  <div style={styles.apiCardActions}>
                    <button onClick={() => navigate(`/admin/tables/${t.id}`)} style={styles.smallBtn}>
                      Open
                    </button>
                    <button onClick={() => openEditTable(t)} style={styles.smallBtn}>
                      Edit
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Right panel: placeholder */}
        <div style={styles.rightPanel}>
          <p style={styles.comingSoonText}>Projects coming soon</p>
        </div>
      </div>

      {/* Setup modal */}
      {showSetup && (
        <div style={styles.backdrop} onClick={() => setShowSetup(false)}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={() => setShowSetup(false)} style={styles.modalClose}>
              ×
            </button>
            <h2 style={styles.modalTitle}>Setup</h2>

            <div style={styles.modalSection}>
              <h3 style={styles.modalSectionTitle}>Your MCP Server URL</h3>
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
            </div>

            <div style={styles.modalSection}>
              <h3 style={styles.modalSectionTitle}>Setup Instructions</h3>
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
            </div>

            <div style={styles.modalSection}>
              <h3 style={styles.modalSectionTitle}>Available MCP Tools</h3>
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
                <li style={styles.toolItem}>
                  <strong style={styles.toolName}>list_apis</strong>
                  <span style={styles.toolDesc}>
                    List all user-defined HTTP APIs with example call snippets.
                  </span>
                </li>
                <li style={styles.toolItem}>
                  <strong style={styles.toolName}>update_api</strong>
                  <span style={styles.toolDesc}>
                    Update an existing API definition by ID.
                  </span>
                </li>
                <li style={styles.toolItem}>
                  <strong style={styles.toolName}>delete_api</strong>
                  <span style={styles.toolDesc}>
                    Delete a user-defined API by ID.
                  </span>
                </li>
              </ul>
            </div>
          </div>
        </div>
      )}

      {/* Invite modal */}
      {showInvite && (
        <div style={styles.backdrop} onClick={() => setShowInvite(false)}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={() => setShowInvite(false)} style={styles.modalClose}>
              ×
            </button>
            <h2 style={styles.modalTitle}>Invites</h2>

            <div style={styles.modalSection}>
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
                <div style={{ ...styles.inputRow, marginTop: '12px' }}>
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
            </div>
          </div>
        </div>
      )}

      {/* Add/Edit API modal */}
      {showApiModal && (
        <div style={styles.backdrop} onClick={closeApiModal}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={closeApiModal} style={styles.modalClose}>
              ×
            </button>
            <h2 style={styles.modalTitle}>{editingApi ? 'Edit API' : 'Add API'}</h2>

            <div style={styles.formGroup}>
              <label style={styles.label}>Name</label>
              <input
                type="text"
                value={apiForm.name}
                onChange={e => setApiForm(prev => ({ ...prev, name: e.target.value }))}
                style={styles.input}
                placeholder="Weather API"
              />
            </div>

            <div style={styles.formGroup}>
              <label style={styles.label}>Description</label>
              <textarea
                value={apiForm.description}
                onChange={e => setApiForm(prev => ({ ...prev, description: e.target.value }))}
                style={styles.textarea}
                rows={3}
                placeholder="Short description of what this API does"
              />
            </div>

            <div style={styles.formGroup}>
              <label style={styles.label}>Method</label>
              <select
                value={apiForm.method}
                onChange={e => setApiForm(prev => ({ ...prev, method: e.target.value }))}
                style={styles.select}
              >
                <option value="GET">GET</option>
                <option value="POST">POST</option>
                <option value="PUT">PUT</option>
                <option value="PATCH">PATCH</option>
                <option value="DELETE">DELETE</option>
              </select>
            </div>

            <div style={styles.formGroup}>
              <label style={styles.label}>URL</label>
              <input
                type="text"
                value={apiForm.url}
                onChange={e => setApiForm(prev => ({ ...prev, url: e.target.value }))}
                style={styles.input}
                placeholder="https://api.example.com/users/{userId}"
              />
            </div>

            <div style={styles.formGroup}>
              <label style={styles.label}>Headers</label>
              {apiForm.headers.map((h, idx) => (
                <div key={idx} style={styles.headerRow}>
                  <input
                    type="text"
                    value={h.key}
                    onChange={e => updateFormHeader(idx, 'key', e.target.value)}
                    style={styles.headerKeyInput}
                    placeholder="Header name"
                  />
                  <input
                    type="text"
                    value={h.value}
                    onChange={e => updateFormHeader(idx, 'value', e.target.value)}
                    style={styles.headerValueInput}
                    placeholder="Value"
                  />
                  <button onClick={() => removeFormHeader(idx)} style={styles.removeHeaderBtn}>
                    ×
                  </button>
                </div>
              ))}
              <button onClick={addFormHeader} style={styles.addHeaderBtn}>
                + Add header
              </button>
            </div>

            {apiFormError && (
              <p style={styles.formError}>{apiFormError}</p>
            )}

            <div style={styles.modalActions}>
              <button onClick={closeApiModal} style={styles.cancelBtn}>
                Cancel
              </button>
              <button
                onClick={handleSaveApi}
                style={styles.saveBtn}
                disabled={apiFormLoading}
              >
                {apiFormLoading ? 'Saving...' : 'Save'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Add/Edit Table modal */}
      {showTableModal && (
        <div style={styles.backdrop} onClick={closeTableModal}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={closeTableModal} style={styles.modalClose}>
              ×
            </button>
            <h2 style={styles.modalTitle}>{editingTable ? 'Edit Table' : 'Add Table'}</h2>

            <div style={styles.formGroup}>
              <label style={styles.label}>Name</label>
              <input
                type="text"
                value={tableForm.name}
                onChange={e => setTableForm(prev => ({ ...prev, name: e.target.value }))}
                style={styles.input}
                placeholder="My Data Table"
              />
            </div>

            <div style={styles.formGroup}>
              <label style={styles.label}>Description</label>
              <textarea
                value={tableForm.description}
                onChange={e => setTableForm(prev => ({ ...prev, description: e.target.value }))}
                style={styles.textarea}
                rows={3}
                placeholder="Short description of what this table stores"
              />
            </div>

            {tableFormError && (
              <p style={styles.formError}>{tableFormError}</p>
            )}

            <div style={styles.modalActions}>
              {editingTable && (
                <button
                  onClick={() => handleDeleteTable(editingTable.id)}
                  style={styles.smallBtnDanger}
                >
                  Delete Table
                </button>
              )}
              <button onClick={closeTableModal} style={styles.cancelBtn}>
                Cancel
              </button>
              <button
                onClick={handleSaveTable}
                style={styles.saveBtn}
                disabled={tableFormLoading}
              >
                {tableFormLoading ? 'Saving...' : 'Save'}
              </button>
            </div>

            {editingTable && (
              <div style={styles.modalSection}>
                <h3 style={styles.modalSectionTitle}>Columns</h3>

                {editingTable.columns.length === 0 ? (
                  <p style={styles.mutedText}>No columns yet</p>
                ) : (
                  <div style={{ display: 'flex', flexWrap: 'wrap' as const, gap: '0' }}>
                    {editingTable.columns.map(col => (
                      <span key={col.name} style={columnChipStyle}>
                        <span>{col.name}</span>
                        <span style={{ color: '#888888' }}>{typeLabels[col.type] ?? col.type}</span>
                        <button
                          onClick={() => handleDropColumn(col.name)}
                          style={styles.removeHeaderBtn}
                        >
                          ×
                        </button>
                      </span>
                    ))}
                  </div>
                )}

                <div style={styles.headerRow}>
                  <input
                    type="text"
                    value={columnForm.name}
                    onChange={e => setColumnForm(prev => ({ ...prev, name: e.target.value }))}
                    style={styles.headerKeyInput}
                    placeholder="Column name"
                  />
                  <select
                    value={columnForm.type}
                    onChange={e => setColumnForm(prev => ({ ...prev, type: e.target.value }))}
                    style={{ ...styles.select, flex: '0 0 auto', padding: '8px 10px', fontSize: '13px' }}
                  >
                    <option value="text">Text</option>
                    <option value="number">Number</option>
                    <option value="decimal">Decimal</option>
                    <option value="date">Date</option>
                  </select>
                  <button
                    onClick={handleAddColumn}
                    style={styles.copyBtn}
                    disabled={columnFormLoading || !columnForm.name.trim()}
                  >
                    {columnFormLoading ? '...' : 'Add'}
                  </button>
                </div>

                {columnFormError && (
                  <p style={styles.formError}>{columnFormError}</p>
                )}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  root: {
    minHeight: '100vh',
    backgroundColor: '#0f0f0f',
    fontFamily: 'system-ui, -apple-system, sans-serif',
    color: '#ffffff',
    display: 'flex',
    flexDirection: 'column',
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
    flexShrink: 0,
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
    gap: '12px',
  },
  headerEmail: {
    color: '#888888',
    fontSize: '14px',
  },
  headerBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '8px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '14px',
    padding: '8px 16px',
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
  body: {
    display: 'flex',
    flex: 1,
    overflow: 'hidden',
  },
  leftPanel: {
    width: '300px',
    flexShrink: 0,
    borderRight: '1px solid #2a2a2a',
    padding: '24px 16px',
    display: 'flex',
    flexDirection: 'column',
    gap: '12px',
    overflowY: 'auto',
  },
  panelHeader: {
    marginBottom: '4px',
  },
  panelTitle: {
    color: '#666666',
    fontSize: '11px',
    fontWeight: 600,
    letterSpacing: '0.08em',
    textTransform: 'uppercase',
  },
  apiList: {
    display: 'flex',
    flexDirection: 'column',
    gap: '8px',
  },
  apiCard: {
    backgroundColor: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    padding: '12px 16px',
    display: 'flex',
    flexDirection: 'column',
    gap: '6px',
  },
  apiCardTop: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: '8px',
  },
  apiName: {
    color: '#ffffff',
    fontWeight: 600,
    fontSize: '14px',
  },
  methodBadge: {
    backgroundColor: '#262626',
    borderRadius: '4px',
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '11px',
    padding: '2px 6px',
    flexShrink: 0,
  },
  apiDesc: {
    color: '#888888',
    fontSize: '12px',
    margin: 0,
    lineHeight: 1.4,
    overflow: 'hidden',
    display: '-webkit-box',
    WebkitLineClamp: 2,
    WebkitBoxOrient: 'vertical',
  },
  apiCardActions: {
    display: 'flex',
    gap: '8px',
    marginTop: '4px',
  },
  smallBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '6px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '12px',
    padding: '4px 10px',
  },
  smallBtnDanger: {
    backgroundColor: 'transparent',
    border: '1px solid #3d1f1f',
    borderRadius: '6px',
    color: '#f87171',
    cursor: 'pointer',
    fontSize: '12px',
    padding: '4px 10px',
  },
  addApiBtn: {
    backgroundColor: 'transparent',
    border: '1px dashed #333333',
    borderRadius: '8px',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '13px',
    padding: '10px',
    marginTop: '4px',
  },
  mutedText: {
    color: '#666666',
    fontSize: '13px',
    margin: 0,
  },
  rightPanel: {
    flex: 1,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  comingSoonText: {
    color: '#444444',
    fontSize: '14px',
    margin: 0,
  },
  // Modal
  backdrop: {
    position: 'fixed',
    inset: 0,
    background: 'rgba(0,0,0,0.7)',
    zIndex: 1000,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  modal: {
    background: '#1a1a1a',
    border: '1px solid #2a2a2a',
    borderRadius: '12px',
    maxWidth: '640px',
    width: '90%',
    maxHeight: '80vh',
    overflow: 'auto',
    padding: '32px',
    position: 'relative',
    display: 'flex',
    flexDirection: 'column',
    gap: '24px',
  },
  modalClose: {
    position: 'absolute',
    top: '16px',
    right: '16px',
    background: 'transparent',
    border: 'none',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '22px',
    lineHeight: 1,
    padding: '4px 8px',
  },
  modalTitle: {
    color: '#ffffff',
    fontSize: '20px',
    fontWeight: 600,
    margin: 0,
  },
  modalSection: {
    display: 'flex',
    flexDirection: 'column',
    gap: '12px',
  },
  modalSectionTitle: {
    color: '#ffffff',
    fontSize: '15px',
    fontWeight: 600,
    margin: 0,
  },
  modalActions: {
    display: 'flex',
    gap: '12px',
    justifyContent: 'flex-end',
    marginTop: '8px',
  },
  // Shared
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
    backgroundColor: '#0f0f0f',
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
    backgroundColor: '#0f0f0f',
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
    gap: '8px',
  },
  toolItem: {
    backgroundColor: '#262626',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    display: 'flex',
    flexDirection: 'column',
    gap: '4px',
    padding: '12px 16px',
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
  // Form fields
  formGroup: {
    display: 'flex',
    flexDirection: 'column',
    gap: '6px',
  },
  label: {
    color: '#cccccc',
    fontSize: '13px',
    fontWeight: 500,
  },
  input: {
    backgroundColor: '#0f0f0f',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '14px',
    outline: 'none',
    padding: '10px 14px',
  },
  textarea: {
    backgroundColor: '#0f0f0f',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '14px',
    outline: 'none',
    padding: '10px 14px',
    resize: 'vertical',
    fontFamily: 'inherit',
  },
  select: {
    backgroundColor: '#0f0f0f',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '14px',
    outline: 'none',
    padding: '10px 14px',
    cursor: 'pointer',
  },
  headerRow: {
    display: 'flex',
    gap: '8px',
    alignItems: 'center',
    marginBottom: '6px',
  },
  headerKeyInput: {
    backgroundColor: '#0f0f0f',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '13px',
    outline: 'none',
    padding: '8px 12px',
    flex: '0 0 40%',
  },
  headerValueInput: {
    backgroundColor: '#0f0f0f',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '13px',
    outline: 'none',
    padding: '8px 12px',
    flex: 1,
  },
  removeHeaderBtn: {
    background: 'transparent',
    border: 'none',
    color: '#f87171',
    cursor: 'pointer',
    fontSize: '18px',
    padding: '0 4px',
    lineHeight: 1,
  },
  addHeaderBtn: {
    backgroundColor: 'transparent',
    border: '1px dashed #333333',
    borderRadius: '6px',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '12px',
    padding: '6px 12px',
    marginTop: '2px',
    alignSelf: 'flex-start',
  },
  formError: {
    color: '#f87171',
    fontSize: '13px',
    margin: 0,
  },
  cancelBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '8px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '14px',
    padding: '10px 20px',
  },
  saveBtn: {
    backgroundColor: '#6366f1',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '14px',
    fontWeight: 500,
    padding: '10px 24px',
  },
  sectionDivider: {
    borderTop: '1px solid #2a2a2a',
    margin: '8px 0',
  },
  panelSectionHeader: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    marginBottom: '4px',
  },
  addSectionBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '6px',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '11px',
    padding: '4px 8px',
  },
};

const columnChipStyle: React.CSSProperties = {
  display: 'inline-flex',
  alignItems: 'center',
  gap: '6px',
  background: '#262626',
  border: '1px solid #2a2a2a',
  borderRadius: '4px',
  padding: '2px 8px',
  fontSize: '12px',
  marginRight: '6px',
  marginBottom: '6px',
};
