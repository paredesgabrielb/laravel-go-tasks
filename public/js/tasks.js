const API = '/api/tasks';


async function loadTasks() {
  const res = await fetch(API);
  const tasks = await res.json();
  const list = document.getElementById('task-list');

  list.innerHTML = tasks.map(t =>`
    <li class="${t.completed ? 'done' : ''}">
      <input type="checkbox" ${t.completed ? 'checked' : ''} onchange="toggleTask(${t.id}, this.checked)">
      <span>${t.title}</span>
      <button class="delete-button" type="button" onclick="deleteTask(${t.id})">Eliminar</button>
    </li>
  `).join('');
}

document.getElementById('task-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const titleInput = document.getElementById('title');
  await fetch(API, {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({title: titleInput.value})
  });
  titleInput.value = '';
  loadTasks();
});

async function toggleTask(id, completed) {
 await fetch(`${API}/${id}`,{
    method:'PATCH',
    headers:{'Content-Type':'application/json'},
    body: JSON.stringify({completed})
  });
  loadTasks();
}

async function deleteTask(id) {
  await fetch(`${API}/${id}`,{
    method: 'DELETE'
  });
  loadTasks();
}

loadTasks();