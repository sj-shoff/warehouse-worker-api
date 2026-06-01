import React, { useEffect, useMemo, useState } from 'react';
import { createRoot } from 'react-dom/client';
import {
  Activity,
  BarChart3,
  Boxes,
  BriefcaseBusiness,
  CalendarDays,
  ClipboardList,
  Edit3,
  LogOut,
  PackageCheck,
  Plus,
  RefreshCw,
  Save,
  Trash2,
  UserCog,
  Users,
  X,
} from 'lucide-react';
import './styles.css';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:7920';

const resources = [
  {
    key: 'users',
    title: 'Аккаунты',
    icon: UserCog,
    path: '/api/users',
    listKey: 'users',
    itemKey: 'user',
    idField: 'id',
    adminOnly: true,
    fields: [
      { name: 'username', label: 'Логин', type: 'text', required: true },
      { name: 'password', label: 'Пароль', type: 'password', required: true, placeholder: 'Новый пароль, минимум 6 символов' },
      {
        name: 'role',
        label: 'Роль',
        type: 'select',
        required: true,
        options: [
          { value: 'employee', label: 'Сотрудник' },
          { value: 'admin', label: 'Админ' },
        ],
      },
      { name: 'worker_id', label: 'Карточка сотрудника', type: 'select', source: 'workers', valueField: 'id', labelField: 'full_name' },
      { name: 'is_active', label: 'Активен', type: 'checkbox' },
    ],
    columns: ['username', 'role', 'worker_id', 'is_active'],
    initial: { username: '', password: '', role: 'employee', worker_id: '', is_active: true },
  },
  {
    key: 'workers',
    title: 'Сотрудники',
    icon: Users,
    path: '/api/workers',
    listKey: 'workers',
    itemKey: 'worker',
    idField: 'id',
    stats: 'worker',
    fields: [
      { name: 'full_name', label: 'ФИО', type: 'text', required: true },
      { name: 'position', label: 'Должность', type: 'select', source: 'positions', valueField: 'name', labelField: 'name', required: true },
      { name: 'qualification_level', label: 'Разряд', type: 'number', integer: true, min: 1, max: 10, required: true },
      { name: 'phone', label: 'Телефон', type: 'text', required: true },
      { name: 'hourly_rate', label: 'Ставка в час', type: 'number', integer: true, min: 0, required: true },
      { name: 'is_active', label: 'Активен', type: 'checkbox' },
    ],
    columns: ['full_name', 'position', 'qualification_level', 'phone', 'hourly_rate', 'is_active'],
    initial: {
      full_name: '',
      position: '',
      qualification_level: 1,
      phone: '',
      hourly_rate: 0,
      is_active: true,
    },
  },
  {
    key: 'positions',
    title: 'Должности',
    icon: BriefcaseBusiness,
    path: '/api/positions',
    listKey: 'positions',
    itemKey: 'position',
    idField: 'id',
    adminOnly: true,
    fields: [
      { name: 'name', label: 'Название', type: 'text', required: true },
      { name: 'description', label: 'Описание', type: 'text' },
    ],
    columns: ['name', 'description'],
    initial: { name: '', description: '' },
  },
  {
    key: 'warehouseZones',
    title: 'Зоны склада',
    icon: Boxes,
    path: '/api/warehouse-zones',
    listKey: 'warehouse_zones',
    itemKey: 'warehouse_zone',
    idField: 'id',
    stats: 'zone',
    adminOnly: false,
    fields: [
      { name: 'name', label: 'Название', type: 'text', required: true },
      { name: 'description', label: 'Описание', type: 'text' },
      {
        name: 'zone_type',
        label: 'Тип зоны',
        type: 'select',
        required: true,
        options: [
          { value: 'storage', label: 'Хранение' },
          { value: 'receiving', label: 'Приемка' },
          { value: 'shipping', label: 'Отгрузка' },
          { value: 'picking', label: 'Комплектация' },
          { value: 'packing', label: 'Упаковка' },
        ],
      },
      { name: 'capacity', label: 'Вместимость', type: 'number', integer: true, min: 1, required: true },
    ],
    columns: ['name', 'zone_type', 'capacity', 'description'],
    initial: { name: '', description: '', zone_type: 'storage', capacity: 100 },
  },
  {
    key: 'shifts',
    title: 'Смены',
    icon: CalendarDays,
    path: '/api/shifts',
    listKey: 'shifts',
    itemKey: 'shift',
    idField: 'id',
    stats: 'shift',
    fields: [
      { name: 'worker_id', label: 'Сотрудник', type: 'select', source: 'workers', valueField: 'id', labelField: 'full_name', required: true },
      { name: 'zone_id', label: 'Зона', type: 'select', source: 'warehouseZones', valueField: 'id', labelField: 'name', required: true },
      { name: 'shift_date', label: 'Дата', type: 'date', required: true },
      { name: 'start_time', label: 'Начало', type: 'time', required: true },
      { name: 'end_time', label: 'Конец', type: 'time', required: true },
      {
        name: 'status',
        label: 'Статус',
        type: 'select',
        options: [
          { value: 'planned', label: 'Планирование' },
          { value: 'completed', label: 'Завершена' },
          { value: 'cancelled', label: 'Отменена' },
        ],
      },
    ],
    columns: ['shift_date', 'start_time', 'end_time', 'status', 'worker_id', 'zone_id'],
    initial: {
      worker_id: '',
      zone_id: '',
      shift_date: new Date().toISOString().slice(0, 10),
      start_time: '08:00:00',
      end_time: '16:00:00',
      status: 'planned',
    },
  },
  {
    key: 'operationTypes',
    title: 'Типы операций',
    icon: ClipboardList,
    path: '/api/operation-types',
    listKey: 'operation_types',
    itemKey: 'operation_type',
    idField: 'id',
    adminOnly: true,
    fields: [
      { name: 'name', label: 'Название', type: 'text', required: true },
      { name: 'description', label: 'Описание', type: 'text' },
      { name: 'base_payment', label: 'Оплата за единицу', type: 'number', integer: true, min: 0, required: true },
    ],
    columns: ['name', 'base_payment', 'description'],
    initial: { name: '', description: '', base_payment: 0 },
  },
  {
    key: 'warehouseOperations',
    title: 'Операции',
    icon: PackageCheck,
    path: '/api/warehouse-operations',
    listKey: 'warehouse_operations',
    itemKey: 'warehouse_operation',
    idField: 'id',
    fields: [
      { name: 'worker_id', label: 'Сотрудник', type: 'select', source: 'workers', valueField: 'id', labelField: 'full_name', required: true },
      { name: 'shift_id', label: 'Смена', type: 'select', source: 'shifts', valueField: 'id', labelField: 'shiftLabel', required: true },
      { name: 'operation_type_id', label: 'Тип операции', type: 'select', source: 'operationTypes', valueField: 'id', labelField: 'name', required: true },
      { name: 'zone_id', label: 'Зона', type: 'derived', source: 'shifts', fromField: 'shift_id', valueField: 'zone_id' },
      { name: 'quantity', label: 'Количество', type: 'number', integer: true, min: 1, required: true },
      { name: 'performed_at', label: 'Выполнено', type: 'datetime-local' },
      { name: 'comment', label: 'Комментарий', type: 'text' },
    ],
    columns: ['performed_at', 'quantity', 'worker_id', 'shift_id', 'operation_type_id', 'zone_id', 'comment'],
    initial: {
      worker_id: '',
      shift_id: '',
      operation_type_id: '',
      zone_id: '',
      quantity: 1,
      performed_at: '',
      comment: '',
    },
  },
];

const labels = {
  id: 'ID',
  full_name: 'ФИО',
  position: 'Должность',
  qualification_level: 'Разряд',
  phone: 'Телефон',
  hourly_rate: 'Ставка',
  is_active: 'Активен',
  name: 'Название',
  description: 'Описание',
  zone_type: 'Тип',
  capacity: 'Вместимость',
  worker_id: 'Сотрудник',
  zone_id: 'Зона',
  shift_id: 'Смена',
  operation_type_id: 'Тип операции',
  shift_date: 'Дата',
  start_time: 'Начало',
  end_time: 'Конец',
  status: 'Статус',
  base_payment: 'Оплата',
  quantity: 'Кол-во',
  performed_at: 'Выполнено',
  comment: 'Комментарий',
  username: 'Логин',
  password: 'Пароль',
  role: 'Роль',
};

const statusLabels = {
  planned: 'Планирование',
  completed: 'Завершена',
  cancelled: 'Отменена',
};

const zoneTypeLabels = {
  storage: 'Хранение',
  receiving: 'Приемка',
  shipping: 'Отгрузка',
  picking: 'Комплектация',
  packing: 'Упаковка',
};

function App() {
  const [auth, setAuth] = useState(null);
  const [authChecked, setAuthChecked] = useState(false);
  const availableResources = useMemo(
    () => resources.filter((resource) => !resource.adminOnly || auth?.user?.role === 'admin'),
    [auth],
  );
  const loadableResources = useMemo(
    () =>
      resources.filter(
        (resource) =>
          !resource.adminOnly ||
          auth?.user?.role === 'admin' ||
          resource.key === 'positions' ||
          resource.key === 'operationTypes',
      ),
    [auth],
  );
  const [activeKey, setActiveKey] = useState('workers');
  const [data, setData] = useState({});
  const [forms, setForms] = useState(() => Object.fromEntries(resources.map((r) => [r.key, r.initial])));
  const [editing, setEditing] = useState({});
  const [loading, setLoading] = useState(false);
  const [notice, setNotice] = useState(null);
  const [details, setDetails] = useState(null);
  const [credentials, setCredentials] = useState(null);

  const active = useMemo(() => availableResources.find((r) => r.key === activeKey) || availableResources[0], [availableResources, activeKey]);
  const lookups = useMemo(() => buildLookups(data), [data]);

  async function request(path, options = {}) {
    const response = await fetch(`${API_URL}${path}`, {
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...(options.headers || {}),
      },
      ...options,
    });

    if (response.status === 204) {
      return null;
    }

    const body = await response.json().catch(() => ({}));
    if (!response.ok) {
      if (response.status === 401) {
        logout();
      }
      const message = humanizeError({
        code: body?.error?.code,
        message: body?.error?.message || `HTTP ${response.status}`,
        path,
        method: options.method || 'GET',
      });
      throw new Error(message);
    }
    return body;
  }

  useEffect(() => {
    async function restoreSession() {
      try {
        const response = await fetch(`${API_URL}/api/me`, {
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
        });
        if (response.ok) {
          const body = await response.json();
          setAuth({ user: body.user });
        }
      } finally {
        setAuthChecked(true);
      }
    }

    restoreSession();
  }, []);

  async function load(resource = active, options = {}) {
    if (!options.silent) {
      setLoading(true);
      setNotice(null);
    }
    try {
      const body = await request(resource.path);
      setData((prev) => ({ ...prev, [resource.key]: body?.[resource.listKey] || [] }));
    } catch (error) {
      setNotice({ type: 'error', text: error.message });
    } finally {
      if (!options.silent) {
        setLoading(false);
      }
    }
  }

  async function loadAll() {
    setLoading(true);
    setNotice(null);
    try {
      const entries = await Promise.all(
        loadableResources.map(async (resource) => {
          const body = await request(resource.path);
          return [resource.key, body?.[resource.listKey] || []];
        }),
      );
      setData(Object.fromEntries(entries));
    } catch (error) {
      setNotice({ type: 'error', text: error.message });
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (auth) {
      loadAll();
    }
  }, [auth, loadableResources.length]);

  useEffect(() => {
    if (!auth) {
      return undefined;
    }

    const refreshLookups = () => {
      for (const key of ['workers', 'warehouseZones', 'shifts', 'operationTypes', 'positions']) {
        const resource = loadableResources.find((item) => item.key === key);
        if (resource) {
          load(resource, { silent: true });
        }
      }
    };

    const intervalID = window.setInterval(refreshLookups, 15000);
    return () => window.clearInterval(intervalID);
  }, [auth, loadableResources.length]);

  useEffect(() => {
    if (active?.adminOnly && auth?.user?.role !== 'admin') {
      setActiveKey('workers');
    }
  }, [auth, active]);

  useEffect(() => {
    setForms((prev) => hydrateSelectDefaults(prev, data, auth?.user));
  }, [data, auth?.user]);

  function updateForm(name, value) {
    setForms((prev) => {
      const nextForm = { ...prev[active.key], [name]: value };
      if (active.key === 'warehouseOperations' && name === 'shift_id') {
        const shift = (data.shifts || []).find((item) => item.id === value);
        nextForm.zone_id = shift?.zone_id || '';
        nextForm.worker_id = shift?.worker_id || nextForm.worker_id || '';
      }
      if (active.key === 'warehouseOperations' && name === 'worker_id') {
        const currentShift = (data.shifts || []).find((item) => item.id === nextForm.shift_id);
        if (!currentShift || currentShift.worker_id !== value || currentShift.status === 'cancelled') {
          const nextShift = (data.shifts || []).find((item) => item.worker_id === value && item.status !== 'cancelled');
          nextForm.shift_id = nextShift?.id || '';
          nextForm.zone_id = nextShift?.zone_id || '';
        }
      }
      return { ...prev, [active.key]: nextForm };
    });
  }

  function preparePayload(resource, form) {
    const payload = {};
    for (const field of resource.fields) {
      const value = form[field.name];
      if (field.type === 'checkbox') {
        payload[field.name] = Boolean(value);
        continue;
      }
      if (field.type === 'derived') {
        if (value !== '' && value !== undefined && value !== null) {
          payload[field.name] = value;
        }
        continue;
      }
      if (value === '' || value === undefined || value === null) {
        continue;
      }
      if (field.type === 'number') {
        payload[field.name] = field.integer ? Number.parseInt(value, 10) : Number(value);
      } else if (field.type === 'time' && String(value).length === 5) {
        payload[field.name] = `${value}:00`;
      } else if (field.type === 'datetime-local') {
        payload[field.name] = new Date(value).toISOString();
      } else {
        payload[field.name] = value;
      }
    }
    return payload;
  }

  async function submit(event) {
    event.preventDefault();
    setNotice(null);

    const id = editing[active.key];
    const method = id ? 'PATCH' : 'POST';
    const path = id ? `${active.path}/${id}` : active.path;

    try {
      const payload = preparePayload(active, forms[active.key]);
      if (active.key === 'users' && editingID && !payload.password) {
        delete payload.password;
      }
      if (auth.user.role === 'employee' && (active.key === 'shifts' || active.key === 'warehouseOperations')) {
        payload.worker_id = auth.user.worker_id;
      }
      if (active.key === 'users' && payload.password && payload.password.length < 6) {
        setNotice({ type: 'error', text: 'Пароль должен быть не короче 6 символов' });
        return;
      }
      const body = await request(path, {
        method,
        body: JSON.stringify(payload),
      });
      if (active.key === 'users' && payload.password) {
        setCredentials({
          username: body?.user?.username || payload.username || activeForm.username,
          password: payload.password,
          role: body?.user?.role || payload.role,
        });
      }
      setNotice({ type: 'success', text: id ? 'Запись обновлена' : 'Запись добавлена' });
      setEditing((prev) => ({ ...prev, [active.key]: null }));
      setForms((prev) => ({ ...prev, [active.key]: active.initial }));
      await loadAll();
    } catch (error) {
      setNotice({ type: 'error', text: error.message });
    }
  }

  function startEdit(row) {
    const next = { ...active.initial };
    for (const field of active.fields) {
      let value = row[field.name];
      if (field.type === 'datetime-local' && value) {
        value = String(value).slice(0, 16);
      }
      if (active.key === 'users' && field.name === 'password') {
        value = '';
      }
      next[field.name] = value ?? active.initial[field.name] ?? '';
    }
    setForms((prev) => ({ ...prev, [active.key]: next }));
    setEditing((prev) => ({ ...prev, [active.key]: row[active.idField] }));
  }

  async function remove(row) {
    setNotice(null);
    try {
      await request(`${active.path}/${row[active.idField]}`, { method: 'DELETE' });
      setNotice({ type: 'success', text: 'Запись удалена' });
      await loadAll();
    } catch (error) {
      setNotice({ type: 'error', text: error.message });
    }
  }

  async function showStats(resource, row) {
    const id = row[resource.idField];
    const path =
      resource.stats === 'worker'
        ? `/api/workers/${id}/statistics`
        : resource.stats === 'zone'
          ? `/api/warehouse-zones/${id}/statistics`
          : `/api/shifts/${id}/summary`;

    try {
      const body = await request(path);
      setDetails({ title: resource.stats === 'shift' ? 'Сводка смены' : 'Статистика', body });
    } catch (error) {
      setNotice({ type: 'error', text: error.message });
    }
  }

  const rows = data[active.key] || [];
  const activeForm = forms[active.key];
  const editingID = editing[active.key];
  const canEditActive = canEditResource(active, auth?.user);

  async function login(username, password) {
    setNotice(null);
    const response = await fetch(`${API_URL}/api/auth/login`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });
    const body = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error('Неверный логин или пароль');
    }
    setAuth({ user: body.user });
  }

  async function logout() {
    await fetch(`${API_URL}/api/auth/logout`, {
      method: 'POST',
      credentials: 'include',
    }).catch(() => {});
    setAuth(null);
    setData({});
    setActiveKey('workers');
  }

  if (!authChecked) {
    return (
      <main className="login-page">
        <section className="login-panel">
          <div className="brand login-brand">
            <Activity size={24} />
            <div>
              <strong>Warehouse Worker</strong>
              <span>проверка сессии</span>
            </div>
          </div>
        </section>
      </main>
    );
  }

  if (!auth) {
    return <LoginPage onLogin={login} />;
  }

  return (
    <main className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <Activity size={24} />
          <div>
            <strong>Warehouse Worker</strong>
            <span>{auth.user.role === 'admin' ? 'администратор' : 'сотрудник'} · {auth.user.username}</span>
          </div>
        </div>

        <nav className="tabs">
          {availableResources.map((resource) => {
            const Icon = resource.icon;
            return (
              <button
                key={resource.key}
                className={resource.key === activeKey ? 'active' : ''}
                onClick={() => setActiveKey(resource.key)}
                title={resource.title}
              >
                <Icon size={18} />
                <span>{resource.title}</span>
              </button>
            );
          })}
        </nav>
        <button className="logout-button" onClick={logout}>
          <LogOut size={18} />
          <span>Выйти</span>
        </button>
      </aside>

      <section className="workspace">
        <header className="topbar">
          <div>
            <h1>{active.title}</h1>
            <p>{rows.length} записей</p>
          </div>
          <button className="icon-button" onClick={loadAll} title="Обновить">
            <RefreshCw size={18} />
          </button>
        </header>

        {notice && <div className={`notice ${notice.type}`}>{notice.text}</div>}

        <section className={`layout ${canEditActive ? '' : 'table-only'}`}>
          {canEditActive && <form className="editor" onSubmit={submit}>
            <div className="editor-title">
              {editingID ? <Edit3 size={18} /> : <Plus size={18} />}
              <h2>{editingID ? 'Редактирование' : 'Новая запись'}</h2>
            </div>

            <div className="form-grid">
              {active.fields.map((field) => (
                <label key={field.name} className={field.type === 'checkbox' ? 'check-field' : ''}>
                  <span>{field.label}</span>
                  {field.type === 'select' ? (
                    <select
                      value={activeForm[field.name] ?? ''}
                      required={field.required}
                      onChange={(event) => updateForm(field.name, event.target.value)}
                    >
                      {selectOptions(field, data, auth.user, active, activeForm).map((option) => (
                        <option key={option.value} value={option.value}>
                          {option.label}
                        </option>
                      ))}
                    </select>
                  ) : field.type === 'derived' ? (
                    <input
                      type="text"
                      value={derivedLabel(field, activeForm, data, lookups)}
                      readOnly
                    />
                  ) : field.type === 'checkbox' ? (
                    <input
                      type="checkbox"
                      checked={Boolean(activeForm[field.name])}
                      onChange={(event) => updateForm(field.name, event.target.checked)}
                    />
                  ) : (
                    <input
                      type={field.type}
                      name={`${active.key}-${field.name}-${editingID ? 'edit' : 'new'}`}
                      autoComplete={field.type === 'password' ? 'new-password' : 'off'}
                      placeholder={active.key === 'users' && editingID && field.name === 'password' ? 'Оставьте пустым, если пароль не меняется' : field.placeholder}
                      step={field.type === 'number' ? (field.integer ? '1' : '0.01') : undefined}
                      min={field.min}
                      max={field.max}
                      value={activeForm[field.name] ?? ''}
                      required={field.required && !(active.key === 'users' && editingID && field.name === 'password')}
                      onChange={(event) => updateForm(field.name, event.target.value)}
                    />
                  )}
                </label>
              ))}
            </div>

            <div className="form-actions">
              <button type="submit">
                <Save size={17} />
                <span>{editingID ? 'Сохранить' : 'Добавить'}</span>
              </button>
              {editingID && (
                <button
                  type="button"
                  className="secondary"
                  onClick={() => {
                    setEditing((prev) => ({ ...prev, [active.key]: null }));
                    setForms((prev) => ({ ...prev, [active.key]: active.initial }));
                  }}
                >
                  <X size={17} />
                  <span>Отмена</span>
                </button>
              )}
            </div>
          </form>}

          <section className="table-panel">
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>ID</th>
                    {active.columns.map((column) => (
                      <th key={column}>{labels[column] || column}</th>
                    ))}
                    <th></th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((row) => (
                    <tr key={row[active.idField]}>
                      <td className="mono">{shortID(row[active.idField])}</td>
                      {active.columns.map((column) => (
                        <td key={column}>{formatCell(column, row[column], lookups)}</td>
                      ))}
                      <td>
                        <div className="row-actions">
                          {canViewStats(active, auth.user, row) && (
                            <button className="icon-button" onClick={() => showStats(active, row)} title="Статистика">
                              <BarChart3 size={16} />
                            </button>
                          )}
                          {canEditRow(active, auth.user, row) && <button className="icon-button" onClick={() => startEdit(row)} title="Редактировать">
                            <Edit3 size={16} />
                          </button>}
                          {canDeleteResource(active, auth.user) && <button className="icon-button danger" onClick={() => remove(row)} title="Удалить">
                            <Trash2 size={16} />
                          </button>}
                        </div>
                      </td>
                    </tr>
                  ))}
                  {!rows.length && (
                    <tr>
                      <td colSpan={active.columns.length + 2} className="empty">
                        {loading ? 'Загрузка...' : 'Нет записей'}
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </section>
      </section>

      {details && (
        <div className="modal-backdrop" onClick={() => setDetails(null)}>
          <section className="modal" onClick={(event) => event.stopPropagation()}>
            <header>
              <h2>{details.title}</h2>
              <button className="icon-button" onClick={() => setDetails(null)} title="Закрыть">
                <X size={18} />
              </button>
            </header>
            <StatsTable body={details.body} lookups={lookups} />
          </section>
        </div>
      )}

      {credentials && (
        <div className="modal-backdrop" onClick={() => setCredentials(null)}>
          <section className="modal credentials-modal" onClick={(event) => event.stopPropagation()}>
            <header>
              <h2>Данные для входа</h2>
              <button className="icon-button" onClick={() => setCredentials(null)} title="Закрыть">
                <X size={18} />
              </button>
            </header>
            <div className="credentials-box">
              <label>
                <span>Логин</span>
                <input value={credentials.username} readOnly />
              </label>
              <label>
                <span>Пароль</span>
                <input value={credentials.password} readOnly />
              </label>
              <label>
                <span>Роль</span>
                <input value={credentials.role === 'admin' ? 'Админ' : 'Сотрудник'} readOnly />
              </label>
            </div>
          </section>
        </div>
      )}
    </main>
  );
}

function LoginPage({ onLogin }) {
  const [username, setUsername] = useState('admin');
  const [password, setPassword] = useState('admin123');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function submit(event) {
    event.preventDefault();
    setError('');
    setLoading(true);
    try {
      await onLogin(username, password);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="login-page">
      <form className="login-panel" onSubmit={submit}>
        <div className="brand login-brand">
          <Activity size={24} />
          <div>
            <strong>Warehouse Worker</strong>
            <span>вход в систему</span>
          </div>
        </div>
        {error && <div className="notice error">{error}</div>}
        <label>
          <span>Логин</span>
          <input value={username} onChange={(event) => setUsername(event.target.value)} required />
        </label>
        <label>
          <span>Пароль</span>
          <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} required />
        </label>
        <button type="submit" disabled={loading}>
          <Save size={17} />
          <span>{loading ? 'Входим...' : 'Войти'}</span>
        </button>
      </form>
    </main>
  );
}

function humanizeError({ code, message, path, method }) {
  const text = String(message || '');
  const normalized = text.toLowerCase();
  const upperMethod = String(method || 'GET').toUpperCase();

  if (code === 'UNAUTHORIZED') return 'Нужно войти в систему';
  if (code === 'FORBIDDEN') return 'Недостаточно прав для этого действия';
  if (code === 'NOT_FOUND') return 'Запись не найдена';
  if (code === 'WORKER_HAS_REFERENCES') return 'Нельзя удалить сотрудника: с ним связаны смены или операции';

  if (upperMethod === 'DELETE' && (normalized.includes('foreign key') || normalized.includes('violates foreign key'))) {
    if (path.includes('/operation-types/')) return 'Нельзя удалить тип операции: по нему уже есть складские операции';
    if (path.includes('/warehouse-zones/')) return 'Нельзя удалить зону склада: с ней связаны смены или операции';
    if (path.includes('/positions/')) return 'Нельзя удалить должность: она назначена сотрудникам';
    if (path.includes('/workers/')) return 'Нельзя удалить сотрудника: с ним связаны смены, операции или аккаунт';
    if (path.includes('/shifts/')) return 'Нельзя удалить смену: с ней связаны складские операции';
    return 'Нельзя удалить запись: на нее ссылаются другие данные';
  }

  if (normalized.includes('duplicate key') || normalized.includes('unique constraint')) {
    if (normalized.includes('workers_phone_key')) return 'Сотрудник с таким телефоном уже существует';
    if (normalized.includes('warehouse_zones_name_key')) return 'Зона склада с таким названием уже существует';
    if (normalized.includes('operation_types_name_key')) return 'Тип операции с таким названием уже существует';
    if (normalized.includes('positions_name_key')) return 'Должность с таким названием уже существует';
    if (normalized.includes('users_username_key')) return 'Аккаунт с таким логином уже существует';
    return 'Запись с такими данными уже существует';
  }

  if (normalized.includes('foreign key')) {
    if (normalized.includes('workers_position')) return 'Выберите существующую должность';
    if (normalized.includes('users_worker_id')) return 'Выберите существующего сотрудника для аккаунта';
    if (normalized.includes('worker_id')) return 'Выберите существующего сотрудника';
    if (normalized.includes('zone_id')) return 'Выберите существующую зону склада';
    if (normalized.includes('shift_id')) return 'Выберите существующую смену';
    if (normalized.includes('operation_type_id')) return 'Выберите существующий тип операции';
    return 'Выбранная связанная запись не найдена';
  }

  if (normalized.includes('end_time must be later than start_time')) return 'Время окончания смены должно быть позже времени начала';
  if (normalized.includes('operation_worker_zone_must_match_shift')) return 'Сотрудник и зона операции должны совпадать с выбранной сменой';
  if (normalized.includes('employee user must be linked') || normalized.includes('users_employee_worker_required')) {
    return 'Аккаунт сотрудника нужно привязать к карточке сотрудника';
  }
  if (normalized.includes('qualification_level')) return 'Разряд должен быть от 1 до 10';
  if (normalized.includes('hourly_rate')) return 'Ставка в час должна быть неотрицательным целым числом';
  if (normalized.includes('base_payment')) return 'Оплата за единицу должна быть неотрицательным целым числом';
  if (normalized.includes('capacity')) return 'Вместимость зоны должна быть больше нуля';
  if (normalized.includes('quantity')) return 'Количество должно быть больше нуля';
  if (normalized.includes('datetime') || normalized.includes('date/time') || normalized.includes('date or time')) {
    return 'Проверьте формат даты и времени';
  }

  return text.replace(/^invalid input:\s*/i, '') || 'Не удалось выполнить действие';
}

function canEditResource(resource, user) {
	if (!resource || !user) return false;
	if (user.role === 'admin') return true;
	return resource.key === 'shifts' || resource.key === 'warehouseOperations';
}

function canEditRow(resource, user) {
  if (!resource || !user) return false;
  if (user.role === 'admin') return true;
  return resource.key === 'warehouseOperations';
}

function canDeleteResource(resource, user) {
  return user.role === 'admin';
}

function canViewStats(resource, user, row) {
  if (!resource?.stats || !user) return false;
  if (user.role === 'admin') return true;
  if (resource.stats === 'worker') return row.id === user.worker_id;
  if (resource.stats === 'shift') return row.worker_id === user.worker_id;
  return false;
}

function buildLookups(data) {
  const byID = (key, label) => Object.fromEntries((data[key] || []).map((item) => [item.id, label(item)]));
  return {
    workers: byID('workers', (item) => item.full_name),
    warehouseZones: byID('warehouseZones', (item) => item.name),
    operationTypes: byID('operationTypes', (item) => item.name),
    shifts: byID('shifts', (item) => shiftLabel(item, data)),
  };
}

function hydrateSelectDefaults(forms, data, user) {
  const next = { ...forms };
  let changed = false;

  for (const resource of resources) {
    let form = next[resource.key] || {};
    if (user?.role === 'employee' && (resource.key === 'shifts' || resource.key === 'warehouseOperations')) {
      if (user.worker_id && form.worker_id !== user.worker_id) {
        next[resource.key] = { ...form, worker_id: user.worker_id };
        form = next[resource.key];
        changed = true;
      }
    }
    for (const field of resource.fields) {
      if (field.type !== 'select' || !field.source || !field.required) {
        continue;
      }

      form = next[resource.key] || {};
      const options = selectOptions(field, data, user, resource, form);
      const currentValue = form[field.name] ? String(form[field.name]) : '';
      if (currentValue && options.some((option) => option.value === currentValue)) {
        continue;
      }

      const firstRealOption = options.find((option) => option.value);
      if (firstRealOption) {
        next[resource.key] = { ...form, [field.name]: firstRealOption.value };
        form = next[resource.key];
        if (resource.key === 'warehouseOperations' && field.name === 'shift_id') {
          const shift = (data.shifts || []).find((item) => item.id === firstRealOption.value);
          next[resource.key] = {
            ...next[resource.key],
            zone_id: shift?.zone_id || next[resource.key].zone_id || '',
            worker_id: shift?.worker_id || next[resource.key].worker_id || '',
          };
          form = next[resource.key];
        }
        changed = true;
      }
    }
  }

  const operationForm = next.warehouseOperations || {};
  const operationShiftOptions = selectOptions(
    { name: 'shift_id', source: 'shifts', valueField: 'id', labelField: 'shiftLabel', required: true },
    data,
    user,
    resources.find((resource) => resource.key === 'warehouseOperations'),
    operationForm,
  );
  const selectedShiftID = operationForm.shift_id ? String(operationForm.shift_id) : '';
  const shiftID =
    selectedShiftID && operationShiftOptions.some((option) => option.value === selectedShiftID)
      ? selectedShiftID
      : operationShiftOptions.find((option) => option.value)?.value || '';

  if (shiftID && shiftID !== operationForm.shift_id) {
    const shift = (data.shifts || []).find((item) => item.id === shiftID);
    next.warehouseOperations = {
      ...operationForm,
      shift_id: shiftID,
      zone_id: shift?.zone_id || '',
      worker_id: shift?.worker_id || operationForm.worker_id || '',
    };
    changed = true;
  } else if (shiftID) {
    const shift = (data.shifts || []).find((item) => item.id === shiftID);
    if (shift && (operationForm.zone_id !== shift.zone_id || operationForm.worker_id !== shift.worker_id)) {
      next.warehouseOperations = { ...operationForm, zone_id: shift.zone_id, worker_id: shift.worker_id };
      changed = true;
    }
  }

  return changed ? next : forms;
}

function derivedLabel(field, form, data, lookups) {
  if (field.name === 'zone_id') {
    const shift = (data[field.source] || []).find((item) => item.id === form[field.fromField]);
    return shift ? lookups.warehouseZones[shift.zone_id] || shortID(shift.zone_id) : 'Выберите смену';
  }
  return '';
}

function StatsTable({ body, lookups }) {
  const rows = flattenStats(body);

  return (
    <div className="stats-table-wrap">
      <table className="stats-table">
        <tbody>
          {rows.map(([key, value]) => (
            <tr key={key}>
              <th>{labels[key] || statsLabels[key] || key}</th>
              <td>{formatStatValue(key, value, lookups)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function flattenStats(body) {
	const root =
		body?.statistics ||
		body?.summary ||
    body?.worker_statistics ||
    body?.zone_statistics ||
    body?.shift_summary ||
		body ||
		{};
	const hiddenKeys = new Set();
	if (root.full_name || root.worker_name) hiddenKeys.add('worker_id');
	if (root.zone_name) hiddenKeys.add('zone_id');

	return Object.entries(root).filter(([key, value]) => {
		if (hiddenKeys.has(key)) return false;
		return value !== null && value !== undefined;
	});
}

function formatStatValue(key, value, lookups) {
  if (key === 'worker_id') return lookups.workers[value] || shortID(value);
  if (key === 'zone_id') return lookups.warehouseZones[value] || shortID(value);
  if (key === 'shift_id') return lookups.shifts[value] || shortID(value);
  if (key === 'status') return statusLabels[value] || value;
  if (typeof value === 'boolean') return value ? 'Да' : 'Нет';
  if (typeof value === 'number') return Number.isInteger(value) ? String(value) : value.toFixed(2);
  return String(value);
}

const statsLabels = {
	full_name: 'Сотрудник',
	worker_name: 'Сотрудник',
	zone_name: 'Зона',
  total_operations: 'Операций',
  total_quantity: 'Количество',
  total_salary: 'Начислено',
  total_payment: 'Оплата',
  completed_shifts: 'Завершенные смены',
  planned_shifts: 'Запланированные смены',
  cancelled_shifts: 'Отмененные смены',
  workers_count: 'Сотрудников',
  shifts_count: 'Смен',
};

function selectOptions(field, data, user, resource, form = {}) {
  if (field.options) {
    return field.options.map((option) => (typeof option === 'string' ? { value: option, label: option } : option));
  }

  let rows = data[field.source] || [];
  if (
    user?.role === 'employee' &&
    field.name === 'worker_id' &&
    (resource?.key === 'shifts' || resource?.key === 'warehouseOperations')
  ) {
    rows = rows.filter((row) => row.id === user.worker_id);
  }
  if (resource?.key === 'warehouseOperations' && field.name === 'shift_id') {
    const selectedWorkerID = user?.role === 'employee' ? user.worker_id : form.worker_id;
    rows = rows.filter((row) => row.status !== 'cancelled');
    if (selectedWorkerID) {
      rows = rows.filter((row) => row.worker_id === selectedWorkerID);
    }
  }
  const options = rows.map((row) => ({
    value: String(row[field.valueField]),
    label: field.labelField === 'shiftLabel' ? shiftLabel(row, data) : String(row[field.labelField] || row[field.valueField]),
  }));

  if (!field.required) {
    return [{ value: '', label: 'Не выбрано' }, ...options];
  }
  return options.length ? options : [{ value: '', label: 'Нет доступных вариантов' }];
}

function shiftLabel(shift, data) {
  const worker = (data.workers || []).find((item) => item.id === shift.worker_id)?.full_name || shortID(shift.worker_id);
  const zone = (data.warehouseZones || []).find((item) => item.id === shift.zone_id)?.name || shortID(shift.zone_id);
  return `${shift.shift_date} · ${worker} · ${zone}`;
}

function shortID(value) {
  if (!value) return '';
  return `${String(value).slice(0, 8)}...`;
}

function formatCell(column, value, lookups) {
  if (typeof value === 'boolean') {
    return value ? 'Да' : 'Нет';
  }
  if (value === null || value === undefined || value === '') {
    return '-';
  }
  if (column === 'worker_id') return lookups.workers[value] || shortID(value);
  if (column === 'zone_id') return lookups.warehouseZones[value] || shortID(value);
  if (column === 'operation_type_id') return lookups.operationTypes[value] || shortID(value);
  if (column === 'shift_id') return lookups.shifts[value] || shortID(value);
  if (column === 'status') return statusLabels[value] || value;
  if (column === 'role') return value === 'admin' ? 'Админ' : 'Сотрудник';
  if (column === 'zone_type') return zoneTypeLabels[value] || value;
  if (column === 'performed_at' && typeof value === 'string') return value.slice(0, 16).replace('T', ' ');
  if (typeof value === 'string' && value.length > 44) {
    return `${value.slice(0, 42)}...`;
  }
  return String(value);
}

createRoot(document.getElementById('root')).render(<App />);
