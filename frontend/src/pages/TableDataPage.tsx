import { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  useReactTable,
  getCoreRowModel,
  flexRender,
  createColumnHelper,
  RowSelectionState,
  ColumnDef,
} from '@tanstack/react-table';
import { api, DataTable, DataTableColumn, DataRecord } from '../api/client';

const PAGE_SIZE = 50;

const RESERVED = new Set(['id', 'created_at', 'updated_at']);

export default function TableDataPage() {
  const { tableId } = useParams<{ tableId: string }>();
  const navigate = useNavigate();

  const [table, setTable] = useState<DataTable | null>(null);
  const [records, setRecords] = useState<DataRecord[]>([]);
  const [page, setPage] = useState(0);
  const [hasNext, setHasNext] = useState(false);
  const [loading, setLoading] = useState(false);
  const [rowSelection, setRowSelection] = useState<RowSelectionState>({});

  const [showAddRow, setShowAddRow] = useState(false);
  const [editingRow, setEditingRow] = useState<DataRecord | null>(null);
  const [showAddColumn, setShowAddColumn] = useState(false);

  const [rowForm, setRowForm] = useState<Record<string, string>>({});
  const [columnForm, setColumnForm] = useState({ name: '', type: 'text' });
  const [formError, setFormError] = useState<string | null>(null);
  const [formLoading, setFormLoading] = useState(false);
  const [deleting, setDeleting] = useState(false);

  // Load table metadata
  const loadTable = useCallback(async () => {
    if (!tableId) return;
    try {
      const t = await api.getTable(tableId);
      setTable(t);
    } catch {
      navigate('/admin');
    }
  }, [tableId, navigate]);

  // Load records for current page
  const loadRecords = useCallback(async (currentPage: number) => {
    if (!tableId) return;
    setLoading(true);
    try {
      // Fetch PAGE_SIZE + 1 to detect if there is a next page
      const rows = await api.listRecords(tableId, PAGE_SIZE + 1, currentPage * PAGE_SIZE);
      if (rows.length > PAGE_SIZE) {
        setRecords(rows.slice(0, PAGE_SIZE));
        setHasNext(true);
      } else {
        setRecords(rows);
        setHasNext(false);
      }
      setRowSelection({});
    } catch {
      setRecords([]);
      setHasNext(false);
    } finally {
      setLoading(false);
    }
  }, [tableId]);

  useEffect(() => {
    api.getMe().catch(() => navigate('/login'));
  }, [navigate]);

  useEffect(() => {
    loadTable();
  }, [loadTable]);

  useEffect(() => {
    loadRecords(page);
  }, [loadRecords, page]);

  function userColumns(): DataTableColumn[] {
    if (!table) return [];
    return table.columns.filter(c => !RESERVED.has(c.name));
  }

  // Build TanStack columns
  const columnHelper = createColumnHelper<DataRecord>();

  const tanstackColumns: ColumnDef<DataRecord, unknown>[] = [
    // Checkbox column
    {
      id: '__select__',
      header: ({ table: t }) => (
        <input
          type="checkbox"
          checked={t.getIsAllRowsSelected()}
          onChange={t.getToggleAllRowsSelectedHandler()}
          style={styles.checkbox}
        />
      ),
      cell: ({ row }) => (
        <input
          type="checkbox"
          checked={row.getIsSelected()}
          onChange={row.getToggleSelectedHandler()}
          style={styles.checkbox}
        />
      ),
      size: 40,
    },
    // id column
    columnHelper.accessor(row => row['id'], {
      id: 'id',
      header: 'id',
      cell: info => <span style={styles.cellMuted}>{String(info.getValue() ?? '')}</span>,
      size: 80,
    }),
    // User-defined columns
    ...(table?.columns ?? [])
      .filter(c => !RESERVED.has(c.name))
      .map(c =>
        columnHelper.accessor(row => row[c.name], {
          id: c.name,
          header: () => (
            <span>
              {c.name}{' '}
              <span style={styles.typeBadge}>{c.type}</span>
            </span>
          ),
          cell: info => String(info.getValue() ?? ''),
        })
      ),
    // created_at / updated_at
    columnHelper.accessor(row => row['created_at'], {
      id: 'created_at',
      header: 'created_at',
      cell: info => <span style={styles.cellMuted}>{String(info.getValue() ?? '')}</span>,
    }),
    columnHelper.accessor(row => row['updated_at'], {
      id: 'updated_at',
      header: 'updated_at',
      cell: info => <span style={styles.cellMuted}>{String(info.getValue() ?? '')}</span>,
    }),
    // Actions column
    {
      id: '__actions__',
      header: '',
      cell: ({ row }) => (
        <div style={{ display: 'flex', gap: '6px' }}>
          <button
            onClick={() => openEditRow(row.original)}
            style={styles.actionBtn}
          >
            Edit
          </button>
          <button
            onClick={() => handleDeleteOne(row.original)}
            style={styles.actionBtnDanger}
          >
            Delete
          </button>
        </div>
      ),
      size: 110,
    },
  ];

  const reactTable = useReactTable({
    data: records,
    columns: tanstackColumns,
    getRowId: row => String(row['id']),
    state: { rowSelection },
    onRowSelectionChange: setRowSelection,
    enableRowSelection: true,
    manualPagination: true,
    getCoreRowModel: getCoreRowModel(),
  });

  // rowSelection keys are now DB id strings (via getRowId above)
  const selectedIds = Object.keys(rowSelection)
    .filter(k => rowSelection[k])
    .map(k => parseInt(k))
    .filter(id => !isNaN(id));

  // --- Row handlers ---

  function openAddRow() {
    const init: Record<string, string> = {};
    for (const c of userColumns()) init[c.name] = '';
    setRowForm(init);
    setFormError(null);
    setShowAddRow(true);
  }

  function openEditRow(record: DataRecord) {
    const init: Record<string, string> = {};
    for (const c of userColumns()) init[c.name] = String(record[c.name] ?? '');
    setRowForm(init);
    setFormError(null);
    setEditingRow(record);
  }

  function closeRowModal() {
    setShowAddRow(false);
    setEditingRow(null);
    setFormError(null);
  }

  async function handleSaveRow() {
    if (!tableId) return;
    setFormLoading(true);
    setFormError(null);
    try {
      const data: DataRecord = {};
      for (const [k, v] of Object.entries(rowForm)) {
        data[k] = v;
      }
      if (editingRow) {
        const rowId = editingRow['id'] as number;
        await api.updateRecord(tableId, rowId, data);
      } else {
        await api.createRecord(tableId, data);
      }
      closeRowModal();
      await loadRecords(page);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to save record');
    } finally {
      setFormLoading(false);
    }
  }

  async function handleDeleteOne(record: DataRecord) {
    if (!tableId || deleting) return;
    if (!window.confirm('Delete this record? This cannot be undone.')) return;
    setDeleting(true);
    try {
      await api.deleteRecord(tableId, record['id'] as number);
      await loadRecords(page);
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete record');
    } finally {
      setDeleting(false);
    }
  }

  async function handleBulkDelete() {
    if (!tableId || selectedIds.length === 0 || deleting) return;
    if (!window.confirm(`Delete ${selectedIds.length} selected record(s)? This cannot be undone.`)) return;
    setDeleting(true);
    try {
      await api.bulkDeleteRecords(tableId, selectedIds);
      await loadRecords(page);
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to bulk delete records');
    } finally {
      setDeleting(false);
    }
  }

  // --- Column handlers ---

  function openAddColumn() {
    setColumnForm({ name: '', type: 'text' });
    setFormError(null);
    setShowAddColumn(true);
  }

  function closeColumnModal() {
    setShowAddColumn(false);
    setFormError(null);
  }

  async function handleSaveColumn() {
    if (!tableId) return;
    setFormLoading(true);
    setFormError(null);
    try {
      await api.addColumn(tableId, { name: columnForm.name, type: columnForm.type });
      closeColumnModal();
      await loadTable();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to add column');
    } finally {
      setFormLoading(false);
    }
  }

  if (!table) {
    return (
      <div style={styles.loading}>
        <span style={styles.loadingText}>Loading...</span>
      </div>
    );
  }

  const totalUserCols = userColumns().length;

  return (
    <div style={styles.root}>
      {/* Page header */}
      <header style={styles.pageHeader}>
        <div style={styles.pageHeaderLeft}>
          <button onClick={() => navigate('/admin')} style={styles.backBtn}>
            ← Back
          </button>
          <h2 style={styles.pageTitle}>{table.name}</h2>
          <span style={styles.rowCountBadge}>
            {totalUserCols} col{totalUserCols !== 1 ? 's' : ''}
          </span>
        </div>
        <button onClick={openAddRow} style={styles.addRowBtn}>
          + Add Row
        </button>
      </header>

      {/* Two-panel body */}
      <div style={styles.body}>
        {/* Left panel: columns */}
        <div style={styles.leftPanel}>
          <div style={styles.panelSectionHeader}>
            <span style={styles.panelTitle}>COLUMNS</span>
          </div>
          <div style={styles.columnList}>
            {/* Reserved columns */}
            {['id', 'created_at', 'updated_at'].map(name => (
              <div key={name} style={styles.columnItem}>
                <span style={styles.columnName}>{name}</span>
                <span style={{ ...styles.typeBadge, ...styles.typeBadgeReserved }}>reserved</span>
              </div>
            ))}
            {/* User columns */}
            {table.columns
              .filter(c => !RESERVED.has(c.name))
              .map(c => (
                <div key={c.name} style={styles.columnItem}>
                  <span style={styles.columnName}>{c.name}</span>
                  <span style={styles.typeBadge}>{c.type}</span>
                </div>
              ))}
          </div>
          <button onClick={openAddColumn} style={styles.addColumnBtn}>
            + Add Column
          </button>
        </div>

        {/* Right panel: table grid */}
        <div style={styles.rightPanel}>
          {/* Bulk toolbar */}
          {selectedIds.length > 0 && (
            <div style={styles.bulkToolbar}>
              <span style={styles.bulkCount}>{selectedIds.length} selected</span>
              <button onClick={handleBulkDelete} style={styles.bulkDeleteBtn} disabled={deleting}>
                {deleting ? 'Deleting...' : `Delete ${selectedIds.length} selected`}
              </button>
            </div>
          )}

          {/* Grid */}
          <div style={styles.tableWrapper}>
            {loading ? (
              <div style={styles.tableLoading}>Loading...</div>
            ) : records.length === 0 ? (
              <div style={styles.tableEmpty}>No records yet. Click "+ Add Row" to get started.</div>
            ) : (
              <table style={styles.table}>
                <thead>
                  {reactTable.getHeaderGroups().map(hg => (
                    <tr key={hg.id}>
                      {hg.headers.map(header => (
                        <th
                          key={header.id}
                          style={{
                            ...styles.th,
                            width: header.getSize() !== 150 ? header.getSize() : undefined,
                          }}
                        >
                          {header.isPlaceholder
                            ? null
                            : flexRender(header.column.columnDef.header, header.getContext())}
                        </th>
                      ))}
                    </tr>
                  ))}
                </thead>
                <tbody>
                  {reactTable.getRowModel().rows.map(row => (
                    <tr key={row.id} style={row.getIsSelected() ? styles.trSelected : styles.tr}>
                      {row.getVisibleCells().map(cell => (
                        <td key={cell.id} style={styles.td}>
                          {flexRender(cell.column.columnDef.cell, cell.getContext())}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>

          {/* Pagination */}
          <div style={styles.pagination}>
            <button
              onClick={() => setPage(p => Math.max(0, p - 1))}
              disabled={page === 0}
              style={page === 0 ? styles.pageBtn : styles.pageBtnActive}
            >
              ← Prev
            </button>
            <span style={styles.pageInfo}>Page {page + 1}</span>
            <button
              onClick={() => setPage(p => p + 1)}
              disabled={!hasNext}
              style={!hasNext ? styles.pageBtn : styles.pageBtnActive}
            >
              Next →
            </button>
          </div>
        </div>
      </div>

      {/* Add / Edit Row modal */}
      {(showAddRow || editingRow !== null) && (
        <div style={styles.backdrop} onClick={closeRowModal}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={closeRowModal} style={styles.modalClose}>×</button>
            <h2 style={styles.modalTitle}>{editingRow ? 'Edit Row' : 'Add Row'}</h2>
            {userColumns().length === 0 ? (
              <p style={styles.mutedText}>No user-defined columns. Add a column first.</p>
            ) : (
              userColumns().map(c => (
                <div key={c.name} style={styles.formGroup}>
                  <label style={styles.label}>{c.name}</label>
                  <input
                    type="text"
                    value={rowForm[c.name] ?? ''}
                    onChange={e =>
                      setRowForm(prev => ({ ...prev, [c.name]: e.target.value }))
                    }
                    style={styles.input}
                    placeholder={c.name}
                  />
                </div>
              ))
            )}
            {formError && <p style={styles.formError}>{formError}</p>}
            <div style={styles.modalActions}>
              <button onClick={closeRowModal} style={styles.cancelBtn}>Cancel</button>
              <button
                onClick={handleSaveRow}
                style={styles.saveBtn}
                disabled={formLoading || userColumns().length === 0}
              >
                {formLoading ? 'Saving...' : 'Save'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Add Column modal */}
      {showAddColumn && (
        <div style={styles.backdrop} onClick={closeColumnModal}>
          <div style={styles.modal} onClick={e => e.stopPropagation()}>
            <button onClick={closeColumnModal} style={styles.modalClose}>×</button>
            <h2 style={styles.modalTitle}>Add Column</h2>
            <div style={styles.formGroup}>
              <label style={styles.label}>Name</label>
              <input
                type="text"
                value={columnForm.name}
                onChange={e => setColumnForm(prev => ({ ...prev, name: e.target.value }))}
                style={styles.input}
                placeholder="column_name"
              />
            </div>
            <div style={styles.formGroup}>
              <label style={styles.label}>Type</label>
              <select
                value={columnForm.type}
                onChange={e => setColumnForm(prev => ({ ...prev, type: e.target.value }))}
                style={styles.select}
              >
                <option value="text">Text</option>
                <option value="number">Number</option>
                <option value="decimal">Decimal</option>
                <option value="date">Date</option>
              </select>
            </div>
            {formError && <p style={styles.formError}>{formError}</p>}
            <div style={styles.modalActions}>
              <button onClick={closeColumnModal} style={styles.cancelBtn}>Cancel</button>
              <button
                onClick={handleSaveColumn}
                style={styles.saveBtn}
                disabled={formLoading || !columnForm.name.trim()}
              >
                {formLoading ? 'Saving...' : 'Add Column'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  root: {
    minHeight: '100vh',
    backgroundColor: '#0a0a0a',
    fontFamily: 'system-ui, -apple-system, sans-serif',
    color: '#e0e0e0',
    display: 'flex',
    flexDirection: 'column',
  },
  loading: {
    minHeight: '100vh',
    backgroundColor: '#0a0a0a',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  loadingText: {
    color: '#888888',
    fontSize: '16px',
  },
  pageHeader: {
    backgroundColor: '#1a1a1a',
    borderBottom: '1px solid #2a2a2a',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: '0 24px',
    height: '56px',
    flexShrink: 0,
  },
  pageHeaderLeft: {
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
  },
  backBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '6px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '13px',
    padding: '6px 12px',
  },
  pageTitle: {
    color: '#ffffff',
    fontSize: '18px',
    fontWeight: 600,
    margin: 0,
  },
  rowCountBadge: {
    backgroundColor: '#262626',
    borderRadius: '4px',
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '11px',
    padding: '2px 7px',
  },
  addRowBtn: {
    backgroundColor: '#4a9eff',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '14px',
    fontWeight: 500,
    padding: '8px 18px',
  },
  body: {
    display: 'flex',
    flex: 1,
    overflow: 'hidden',
  },
  leftPanel: {
    width: '220px',
    flexShrink: 0,
    borderRight: '1px solid #2a2a2a',
    padding: '20px 14px',
    display: 'flex',
    flexDirection: 'column',
    gap: '8px',
    overflowY: 'auto',
  },
  panelSectionHeader: {
    marginBottom: '4px',
  },
  panelTitle: {
    color: '#666666',
    fontSize: '11px',
    fontWeight: 600,
    letterSpacing: '0.08em',
    textTransform: 'uppercase' as const,
  },
  columnList: {
    display: 'flex',
    flexDirection: 'column',
    gap: '4px',
  },
  columnItem: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: '6px 10px',
    backgroundColor: '#1a1a1a',
    borderRadius: '6px',
    border: '1px solid #2a2a2a',
  },
  columnName: {
    color: '#e0e0e0',
    fontSize: '13px',
    fontFamily: 'monospace',
  },
  typeBadge: {
    backgroundColor: '#262626',
    borderRadius: '4px',
    color: '#a78bfa',
    fontFamily: 'monospace',
    fontSize: '10px',
    padding: '2px 6px',
    flexShrink: 0,
  },
  typeBadgeReserved: {
    color: '#888888',
  },
  addColumnBtn: {
    backgroundColor: 'transparent',
    border: '1px dashed #333333',
    borderRadius: '8px',
    color: '#888888',
    cursor: 'pointer',
    fontSize: '13px',
    padding: '8px',
    marginTop: '4px',
  },
  rightPanel: {
    flex: 1,
    display: 'flex',
    flexDirection: 'column',
    overflow: 'hidden',
  },
  bulkToolbar: {
    backgroundColor: '#1a1a1a',
    borderBottom: '1px solid #2a2a2a',
    display: 'flex',
    alignItems: 'center',
    gap: '16px',
    padding: '8px 20px',
    flexShrink: 0,
  },
  bulkCount: {
    color: '#cccccc',
    fontSize: '13px',
  },
  bulkDeleteBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #3d1f1f',
    borderRadius: '6px',
    color: '#f87171',
    cursor: 'pointer',
    fontSize: '12px',
    padding: '5px 12px',
  },
  tableWrapper: {
    flex: 1,
    overflowX: 'auto',
    overflowY: 'auto',
    padding: '16px 20px',
  },
  tableLoading: {
    color: '#888888',
    fontSize: '14px',
    padding: '24px',
    textAlign: 'center' as const,
  },
  tableEmpty: {
    color: '#666666',
    fontSize: '14px',
    padding: '40px',
    textAlign: 'center' as const,
  },
  table: {
    borderCollapse: 'collapse' as const,
    width: '100%',
    fontSize: '13px',
  },
  th: {
    backgroundColor: '#1a1a1a',
    borderBottom: '1px solid #2a2a2a',
    color: '#888888',
    fontSize: '11px',
    fontWeight: 600,
    letterSpacing: '0.05em',
    padding: '8px 12px',
    textAlign: 'left' as const,
    whiteSpace: 'nowrap' as const,
  },
  tr: {
    borderBottom: '1px solid #1e1e1e',
  },
  trSelected: {
    backgroundColor: '#1a2030',
    borderBottom: '1px solid #1e1e1e',
  },
  td: {
    color: '#e0e0e0',
    padding: '8px 12px',
    verticalAlign: 'top' as const,
    whiteSpace: 'nowrap' as const,
    maxWidth: '280px',
    overflow: 'hidden',
    textOverflow: 'ellipsis',
  },
  cellMuted: {
    color: '#888888',
    fontFamily: 'monospace',
    fontSize: '12px',
  },
  checkbox: {
    cursor: 'pointer',
    accentColor: '#4a9eff',
  },
  actionBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '4px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '11px',
    padding: '3px 8px',
  },
  actionBtnDanger: {
    backgroundColor: 'transparent',
    border: '1px solid #3d1f1f',
    borderRadius: '4px',
    color: '#f87171',
    cursor: 'pointer',
    fontSize: '11px',
    padding: '3px 8px',
  },
  pagination: {
    borderTop: '1px solid #2a2a2a',
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
    padding: '10px 20px',
    flexShrink: 0,
  },
  pageBtn: {
    backgroundColor: 'transparent',
    border: '1px solid #222222',
    borderRadius: '6px',
    color: '#555555',
    cursor: 'default',
    fontSize: '13px',
    padding: '6px 14px',
  },
  pageBtnActive: {
    backgroundColor: 'transparent',
    border: '1px solid #333333',
    borderRadius: '6px',
    color: '#cccccc',
    cursor: 'pointer',
    fontSize: '13px',
    padding: '6px 14px',
  },
  pageInfo: {
    color: '#888888',
    fontSize: '13px',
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
    maxWidth: '480px',
    width: '90%',
    maxHeight: '80vh',
    overflow: 'auto',
    padding: '32px',
    position: 'relative',
    display: 'flex',
    flexDirection: 'column',
    gap: '20px',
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
  modalActions: {
    display: 'flex',
    gap: '12px',
    justifyContent: 'flex-end',
  },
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
    backgroundColor: '#0a0a0a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '14px',
    outline: 'none',
    padding: '10px 14px',
  },
  select: {
    backgroundColor: '#0a0a0a',
    border: '1px solid #2a2a2a',
    borderRadius: '8px',
    color: '#ffffff',
    fontSize: '14px',
    outline: 'none',
    padding: '10px 14px',
    cursor: 'pointer',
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
    backgroundColor: '#4a9eff',
    border: 'none',
    borderRadius: '8px',
    color: '#ffffff',
    cursor: 'pointer',
    fontSize: '14px',
    fontWeight: 500,
    padding: '10px 24px',
  },
  mutedText: {
    color: '#666666',
    fontSize: '13px',
    margin: 0,
  },
};
