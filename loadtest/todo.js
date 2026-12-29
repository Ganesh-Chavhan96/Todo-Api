import http from 'k6/http';

const url = 'http://localhost:8080/v1/todos';
const count = Number(__ENV.count || 100);
const op = __ENV.op || 'create'; // 'create' or 'delete'

export default function () {
  if (op === 'create') {
    for (let i = 0; i < count; i++) {
      http.post(
        url,
        JSON.stringify({ name: 'todo ' + (i + 1), status: 'pending' }),
        { headers: { 'Content-Type': 'application/json' } }
      );
    }
    console.log('created ' + count + ' todos');
  }

  if (op === 'delete') {
    const res = http.get(url);
    const todos = res.json() || [];
    for (let i = 0; i < todos.length; i++) {
      http.del(url + '/' + todos[i].id);
    }
    console.log('deleted ' + todos.length + ' todos');
  }
}
