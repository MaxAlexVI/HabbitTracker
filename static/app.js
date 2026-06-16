const state = {
  habits: [],
  summary: null,
  date: new Date(),
  filter: "all",
  query: "",
  pendingDelete: null,
};

const els = {
  datePicker: document.querySelector("#datePicker"),
  prevDay: document.querySelector("#prevDay"),
  nextDay: document.querySelector("#nextDay"),
  form: document.querySelector("#habitForm"),
  list: document.querySelector("#habitList"),
  empty: document.querySelector("#emptyState"),
  template: document.querySelector("#habitTemplate"),
  todayScore: document.querySelector("#todayScore"),
  focusScore: document.querySelector("#focusScore"),
  streakScore: document.querySelector("#streakScore"),
  attention: document.querySelector("#attentionBox"),
  search: document.querySelector("#searchInput"),
  filters: document.querySelectorAll("[data-filter]"),
  confirmDialog: document.querySelector("#confirmDialog"),
  confirmText: document.querySelector("#confirmText"),
  cancelDelete: document.querySelector("#cancelDelete"),
  confirmDelete: document.querySelector("#confirmDelete"),
};

function toDateInput(date) {
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 10);
}

function fromDateInput(value) {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day);
}

async function request(path, options = {}) {
  const response = await fetch(path, {
    headers: { "Content-Type": "application/json", ...(options.headers || {}) },
    ...options,
  });
  if (!response.ok) {
    const payload = await response.json().catch(() => ({}));
    throw new Error(payload.error || "request failed");
  }
  if (response.status === 204) {
    return null;
  }
  return response.json();
}

async function load() {
  const date = toDateInput(state.date);
  const [habits, summary] = await Promise.all([
    request(`/api/habits?date=${date}`),
    request(`/api/summary?date=${date}`),
  ]);
  state.habits = habits;
  state.summary = summary;
  render();
}

function render() {
  els.datePicker.value = toDateInput(state.date);
  renderSummary();
  renderAttention();
  renderHabits();
}

function renderSummary() {
  const summary = state.summary || {};
  els.todayScore.textContent = `${summary.done_today || 0}/${summary.total_habits || 0}`;
  els.focusScore.textContent = `${summary.completion_percent || 0}%`;
  els.streakScore.textContent = `${summary.longest_streak || 0}`;
}

function renderAttention() {
  const items = state.summary?.needs_attention || [];
  if (items.length === 0) {
    els.attention.hidden = true;
    els.attention.textContent = "";
    return;
  }
  els.attention.hidden = false;
  els.attention.textContent = `В фокусе: ${items.map((item) => item.name).join(", ")}`;
}

function renderHabits() {
  const habits = filteredHabits();
  els.list.replaceChildren();
  els.empty.hidden = habits.length > 0;

  for (const habit of habits) {
    const node = els.template.content.firstElementChild.cloneNode(true);
    node.style.setProperty("--habit-color", habit.color);
    node.classList.toggle("done", habit.today_done);
    node.querySelector("h3").textContent = habit.name;
    node.querySelector(".category").textContent = habit.category;

    const description = node.querySelector(".description");
    description.textContent = habit.description || "";
    description.hidden = !habit.description;

    node.querySelector(".streak").textContent = `Серия ${habit.current_streak}`;
    node.querySelector(".weekly").textContent = `Неделя ${habit.done_this_week}/${habit.weekly_goal}`;
    node.querySelector(".rate").textContent = `Ритм ${habit.completion_rate}%`;

    const checkButton = node.querySelector(".check-button");
    checkButton.title = habit.today_done ? "Снять отметку" : "Отметить";
    checkButton.addEventListener("click", () => toggleHabit(habit));

    node.querySelector(".delete-button").addEventListener("click", () => askDeleteHabit(habit));

    const heatmap = node.querySelector(".heatmap");
    for (const day of habit.last_30_days) {
      const cell = document.createElement("span");
      cell.className = day.done ? "done" : "";
      cell.title = day.date;
      heatmap.append(cell);
    }

    const form = node.querySelector(".checkin-form");
    form.mood.value = habit.today_checkin?.mood || "";
    form.note.value = habit.today_checkin?.note || "";
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      saveCheckinNote(habit, form);
    });

    els.list.append(node);
  }
}

function filteredHabits() {
  const query = state.query.trim().toLowerCase();
  return state.habits.filter((habit) => {
    if (state.filter === "open" && habit.today_done) return false;
    if (state.filter === "done" && !habit.today_done) return false;
    if (!query) return true;
    return `${habit.name} ${habit.category} ${habit.description}`.toLowerCase().includes(query);
  });
}

async function toggleHabit(habit) {
  await request(`/api/habits/${habit.id}/checkins`, {
    method: "POST",
    body: JSON.stringify({
      date: toDateInput(state.date),
      done: !habit.today_done,
      mood: habit.today_checkin?.mood || "",
      note: habit.today_checkin?.note || "",
    }),
  });
  await load();
}

async function saveCheckinNote(habit, form) {
  await request(`/api/habits/${habit.id}/checkins`, {
    method: "POST",
    body: JSON.stringify({
      date: toDateInput(state.date),
      done: true,
      mood: form.mood.value,
      note: form.note.value,
    }),
  });
  await load();
}

function askDeleteHabit(habit) {
  state.pendingDelete = habit;
  els.confirmText.textContent = `\u041f\u0440\u0438\u0432\u044b\u0447\u043a\u0430 "${habit.name}" \u0431\u0443\u0434\u0435\u0442 \u043f\u043e\u043b\u043d\u043e\u0441\u0442\u044c\u044e \u0443\u0434\u0430\u043b\u0435\u043d\u0430 \u0432\u043c\u0435\u0441\u0442\u0435 \u0441\u043e \u0432\u0441\u0435\u0439 \u0438\u0441\u0442\u043e\u0440\u0438\u0435\u0439 \u043e\u0442\u043c\u0435\u0442\u043e\u043a. \u042d\u0442\u043e \u0434\u0435\u0439\u0441\u0442\u0432\u0438\u0435 \u043d\u0435\u043b\u044c\u0437\u044f \u043e\u0442\u043c\u0435\u043d\u0438\u0442\u044c.`;
  els.confirmDialog.showModal();
}

async function deleteHabit(habit) {
  await request(`/api/habits/${habit.id}`, { method: "DELETE" });
  await load();
}

els.form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = new FormData(els.form);
  await request("/api/habits", {
    method: "POST",
    body: JSON.stringify({
      name: form.get("name"),
      category: form.get("category"),
      weekly_goal: Number(form.get("weekly_goal")),
      color: form.get("color"),
      description: form.get("description"),
    }),
  });
  els.form.reset();
  document.querySelector("#habitColor").value = "#2f7df6";
  document.querySelector("#weeklyGoal").value = "7";
  await load();
});

els.datePicker.addEventListener("change", () => {
  state.date = fromDateInput(els.datePicker.value);
  load();
});

els.prevDay.addEventListener("click", () => {
  state.date.setDate(state.date.getDate() - 1);
  load();
});

els.nextDay.addEventListener("click", () => {
  state.date.setDate(state.date.getDate() + 1);
  load();
});

els.search.addEventListener("input", () => {
  state.query = els.search.value;
  renderHabits();
});

for (const button of els.filters) {
  button.addEventListener("click", () => {
    state.filter = button.dataset.filter;
    for (const item of els.filters) item.classList.toggle("active", item === button);
    renderHabits();
  });
}

els.cancelDelete.addEventListener("click", () => {
  state.pendingDelete = null;
  els.confirmDialog.close();
});

els.confirmDelete.addEventListener("click", async () => {
  if (!state.pendingDelete) return;
  const habit = state.pendingDelete;
  state.pendingDelete = null;
  els.confirmDialog.close();
  await deleteHabit(habit);
});

load().catch((error) => {
  els.attention.hidden = false;
  els.attention.textContent = error.message;
});
