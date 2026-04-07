const apiBase = '/api/v1/tasks';
const form = document.getElementById('task-form');
const taskIdInput = document.getElementById('task-id');
const titleInput = document.getElementById('title');
const descriptionInput = document.getElementById('description');
const statusInput = document.getElementById('status');
const scheduledAtInput = document.getElementById('scheduled_at');
const recurrenceTypeInput = document.getElementById('recurrence_type');
const everyNDaysInput = document.getElementById('every_n_days');
const dayOfMonthInput = document.getElementById('day_of_month');
const parityInput = document.getElementById('parity');
const startDateInput = document.getElementById('start_date');
const endDateInput = document.getElementById('end_date');
const specificDatesInput = document.getElementById('specific_dates');
const formMessage = document.getElementById('form-message');
const tableMessage = document.getElementById('table-message');
const tasksBody = document.getElementById('tasks-body');
const submitBtn = document.getElementById('submit-btn');
const resetBtn = document.getElementById('reset-btn');
const refreshBtn = document.getElementById('refresh-btn');
const modeBadge = document.getElementById('mode-badge');
const formSubtitle = document.getElementById('form-subtitle');

const recurrenceFields = {
  daily: ['field-every-n-days', 'field-start-date', 'field-end-date'],
  monthly_day: ['field-day-of-month', 'field-start-date', 'field-end-date'],
  month_parity: ['field-parity', 'field-start-date', 'field-end-date'],
  specific_dates: ['field-specific-dates'],
};

const statusLabels = {
  new: 'Новая',
  in_progress: 'В работе',
  done: 'Выполнена',
  cancelled: 'Отменена',
};

const recurrenceLabels = {
  daily: 'Каждый n-й день',
  monthly_day: 'Каждое число месяца',
  specific_dates: 'Конкретные даты',
  month_parity: 'Четные/нечетные дни',
};

function setMessage(element, text, type = '') {
  element.textContent = text || '';
  element.className = `message${type ? ` ${type}` : ''}`;
}

function toDatetimeLocal(value) {
  if (!value) return '';
  const date = new Date(value);
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 16);
}

function toDateInput(value) {
  if (!value) return '';
  return new Date(value).toISOString().slice(0, 10);
}

function formatDate(value) {
  if (!value) return '—';
  return new Date(value).toLocaleString('ru-RU', {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
  });
}

function escapeHtml(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

function showRecurrenceFields() {
  document.querySelectorAll('.recurrence-field').forEach(el => el.classList.add('hidden'));
  const type = recurrenceTypeInput.value;
  (recurrenceFields[type] || []).forEach(id => document.getElementById(id).classList.remove('hidden'));
}

function getPayload() {
  const payload = {
    title: titleInput.value.trim(),
    description: descriptionInput.value.trim(),
    status: statusInput.value,
    scheduled_at: scheduledAtInput.value ? new Date(scheduledAtInput.value).toISOString() : null,
  };

  const type = recurrenceTypeInput.value;
  if (!type) return payload;

  payload.recurrence = { type };

  if (type === 'daily') {
    payload.recurrence.every_n_days = Number(everyNDaysInput.value || 1);
    payload.recurrence.start_date = startDateInput.value || null;
    payload.recurrence.end_date = endDateInput.value || null;
  }
  if (type === 'monthly_day') {
    payload.recurrence.day_of_month = Number(dayOfMonthInput.value || 1);
    payload.recurrence.start_date = startDateInput.value || null;
    payload.recurrence.end_date = endDateInput.value || null;
  }
  if (type === 'month_parity') {
    payload.recurrence.parity = parityInput.value;
    payload.recurrence.start_date = startDateInput.value || null;
    payload.recurrence.end_date = endDateInput.value || null;
  }
  if (type === 'specific_dates') {
    payload.recurrence.specific_dates = specificDatesInput.value
      .split(',')
      .map(x => x.trim())
      .filter(Boolean);
  }

  return payload;
}

function resetRecurrenceFields() {
  recurrenceTypeInput.value = '';
  everyNDaysInput.value = 1;
  dayOfMonthInput.value = 1;
  parityInput.value = 'even';
  startDateInput.value = '';
  endDateInput.value = '';
  specificDatesInput.value = '';
  showRecurrenceFields();
}

function resetForm(clearMessage = true) {
  taskIdInput.value = '';
  form.reset();
  statusInput.value = 'new';
  submitBtn.textContent = 'Создать задачу';
  modeBadge.textContent = 'Создание';
  formSubtitle.textContent = 'Создайте новую задачу для персонала';
  resetRecurrenceFields();
  if (clearMessage) setMessage(formMessage, '');
}

async function request(url, options = {}) {
  const response = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(options.headers || {}) },
    ...options,
  });

  if (response.status === 204) return null;
  const data = await response.json().catch(() => null);
  if (!response.ok) throw new Error(data?.error || 'Не удалось выполнить запрос');
  return data;
}

function recurrenceSummary(task) {
  if (!task.recurrence) return 'Обычная задача';
  const rec = task.recurrence;
  if (rec.type === 'daily') return `${recurrenceLabels[rec.type]}: каждые ${rec.every_n_days} дн.`;
  if (rec.type === 'monthly_day') return `${recurrenceLabels[rec.type]}: ${rec.day_of_month} число`;
  if (rec.type === 'month_parity') return `${recurrenceLabels[rec.type]}: ${rec.parity === 'even' ? 'четные' : 'нечетные'}`;
  if (rec.type === 'specific_dates') return `${recurrenceLabels[rec.type]}: ${(rec.specific_dates || []).length} дат`;
  return rec.type;
}

function startEditing(task) {
  taskIdInput.value = task.id;
  titleInput.value = task.title;
  descriptionInput.value = task.description;
  statusInput.value = task.status;
  scheduledAtInput.value = toDatetimeLocal(task.scheduled_at);
  resetRecurrenceFields();

  if (task.recurrence) {
    recurrenceTypeInput.value = task.recurrence.type;
    if (task.recurrence.every_n_days) everyNDaysInput.value = task.recurrence.every_n_days;
    if (task.recurrence.day_of_month) dayOfMonthInput.value = task.recurrence.day_of_month;
    if (task.recurrence.parity) parityInput.value = task.recurrence.parity;
    if (task.recurrence.start_date) startDateInput.value = toDateInput(task.recurrence.start_date);
    if (task.recurrence.end_date) endDateInput.value = toDateInput(task.recurrence.end_date);
    if (task.recurrence.specific_dates?.length) {
      specificDatesInput.value = task.recurrence.specific_dates.map(toDateInput).join(', ');
    }
  }

  showRecurrenceFields();
  submitBtn.textContent = 'Сохранить изменения';
  modeBadge.textContent = 'Редактирование';
  formSubtitle.textContent = `Редактирование задачи #${task.id}`;
  setMessage(formMessage, 'Вы редактируете существующую задачу.', 'success');
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

async function removeTask(id) {
  if (!confirm(`Удалить задачу #${id}?`)) return;
  try {
    await request(`${apiBase}/${id}`, { method: 'DELETE' });
    setMessage(tableMessage, `Задача #${id} удалена.`, 'success');
    if (taskIdInput.value === String(id)) resetForm();
    await loadTasks();
  } catch (error) {
    setMessage(tableMessage, error.message, 'error');
  }
}

function renderTasks(tasks) {
  if (!tasks.length) {
    tasksBody.innerHTML = '<tr><td colspan="7" class="empty-state">Задач пока нет. Создайте первую запись через форму выше.</td></tr>';
    return;
  }

  tasksBody.innerHTML = tasks.map(task => {
    const typeLabel = task.is_template ? 'Шаблон' : (task.source_task_id ? `Экземпляр #${task.source_task_id}` : 'Обычная');
    return `
      <tr>
        <td>#${task.id}</td>
        <td>
          <div class="task-title">${escapeHtml(task.title)}</div>
          <div class="task-desc">${escapeHtml(task.description || 'Без описания')}</div>
          ${task.recurrence ? `<div class="task-meta">${escapeHtml(recurrenceSummary(task))}</div>` : ''}
        </td>
        <td><span class="type-pill ${task.is_template ? 'template' : 'instance'}">${escapeHtml(typeLabel)}</span></td>
        <td><span class="status-pill status-${task.status}">${statusLabels[task.status] || task.status}</span></td>
        <td>${formatDate(task.scheduled_at)}</td>
        <td>${formatDate(task.created_at)}</td>
        <td>
          <div class="row-actions">
            <button class="btn btn-secondary" data-edit="${task.id}">Редактировать</button>
            <button class="btn btn-danger" data-delete="${task.id}">Удалить</button>
          </div>
        </td>
      </tr>
    `;
  }).join('');

  tasksBody.querySelectorAll('[data-edit]').forEach(button => {
    button.addEventListener('click', () => {
      const task = tasks.find(item => item.id === Number(button.dataset.edit));
      if (task) startEditing(task);
    });
  });
  tasksBody.querySelectorAll('[data-delete]').forEach(button => {
    button.addEventListener('click', () => removeTask(Number(button.dataset.delete)));
  });
}

async function loadTasks() {
  setMessage(tableMessage, 'Загружаем задачи...');
  try {
    const tasks = await request(apiBase);
    renderTasks(tasks);
    setMessage(tableMessage, `Загружено задач: ${tasks.length}.`, 'success');
  } catch (error) {
    tasksBody.innerHTML = '';
    setMessage(tableMessage, error.message, 'error');
  }
}

form.addEventListener('submit', async event => {
  event.preventDefault();
  setMessage(formMessage, 'Сохраняем...');

  const id = taskIdInput.value;
  const payload = getPayload();

  try {
    if (id) {
      await request(`${apiBase}/${id}`, { method: 'PUT', body: JSON.stringify(payload) });
      setMessage(formMessage, `Задача #${id} обновлена.`, 'success');
    } else {
      const created = await request(apiBase, { method: 'POST', body: JSON.stringify(payload) });
      setMessage(formMessage, `Задача #${created.id} создана.`, 'success');
    }
    resetForm(false);
    await loadTasks();
  } catch (error) {
    setMessage(formMessage, error.message, 'error');
  }
});

recurrenceTypeInput.addEventListener('change', showRecurrenceFields);
resetBtn.addEventListener('click', resetForm);
refreshBtn.addEventListener('click', loadTasks);

resetForm();
loadTasks();
