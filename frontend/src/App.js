import React, { useState, useEffect } from 'react';
import './App.css';

function App() {
  const [user, setUser] = useState(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [allUsers, setAllUsers] = useState([]);
  const [showAdmin, setShowAdmin] = useState(false);

  // === Загрузка профиля при старте ===
  useEffect(() => {
    const token = localStorage.getItem('token');
    if (token) fetchProfile(token);
  }, []);

  // === Загрузка всех пользователей (только админ) ===
  useEffect(() => {
    const token = localStorage.getItem('token');
    if (token && user?.role === 'admin') {
      fetchUsers(token);
    }
  }, [user]);

  const fetchUsers = async (token) => {
    try {
      const res = await fetch('http://localhost:8080/api/users', {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (res.ok) {
        const data = await res.json();
        setAllUsers(data);
      }
    } catch (err) {
      console.error("Ошибка загрузки пользователей");
    }
  };

  const fetchProfile = async (token) => {
    try {
      const res = await fetch('http://localhost:8080/api/me', {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      const data = await res.json();
      if (res.ok) {
        setUser(data.user);
        localStorage.setItem('token', token);
      } else {
        localStorage.removeItem('token');
      }
    } catch (err) {
      setError('Сервер недоступен');
    }
  };

  const handleLogin = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      const res = await fetch('http://localhost:8080/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });
      const data = await res.json();
      if (res.ok) {
        localStorage.setItem('token', data.token);
        setUser(data.user);
      } else {
        setError(data.error || 'Ошибка входа');
      }
    } catch (err) {
      setError('Нет связи с сервером');
    }
    setLoading(false);
  };

  const handleLogout = () => {
    localStorage.removeItem('token');
    setUser(null);
    setEmail('');
    setPassword('');
    setAllUsers([]);
    setShowAdmin(false);
  };

  // === ЗАДАЧИ ПО РОЛИ ===
  const getTasks = (role) => {
    const tasks = {
      it: [
        "Починить сервер в офисе №3",
        "Настроить Wi-Fi в конференц-зале",
        "Обновить ПО на 10 компьютерах",
        "Проверить резервные копии",
        "Развернуть VPN для удалёнки",
        "Помочь инженерам с AutoCAD"
      ],
      engineer: [
        "Провести топосъёмку участка №7",
        "Составить отчёт по Кумтору",
        "Проверить геодезические данные ГЭС",
        "Подготовить чертежи для дороги"
      ],
      accountant: [
        "Закрыть отчёт за октябрь",
        "Подготовить зарплатные ведомости",
        "Согласовать смету с Минфином"
      ],
      lawyer: [
        "Проверить договор с подрядчиком",
        "Подготовить иск в суд",
        "Обновить реестр НПА"
      ],
      hr: [
        "Оформить отпуск сотруднику",
        "Провести собеседование",
        "Обновить личные дела"
      ],
      lab: [
        "Провести анализ грунта №124",
        "Калибровка оборудования",
        "Подготовить отчёт по химии"
      ],
      mechanic: [
        "ТО буровой установки",
        "Ремонт КАМАЗа",
        "Проверить генератор"
      ],
      driver: [
        "Доставить оборудование на объект",
        "ТО автомобиля",
        "Вести путевой лист"
      ],
      worker: [
        "Подготовить шурф №5",
        "Убрать территорию",
        "Помочь в бурении"
      ],
      admin: [
        "Проверить отчёты отделов",
        "Согласовать закупки",
        "Провести совещание"
      ]
    };
    return tasks[role] || ["Выполнить задание руководителя"];
  };

  // === ТРЕБОВАНИЯ ПО ДОЛЖНОСТИ ===
  const getRequirements = (position) => {
    const req = {
      "Главный инженер": "Высшее, 5+ лет руководства, знание ГОСТов, СНиПов",
      "Заведующий сектором по управлению человеческими ресурсами и делопроизводства": "Высшее (юриспруденция), 3+ года, ТК КР",
      "Главный специалист по информационным системам": "Высшее, без стажа, знание IT-систем",
      "Заведующий отделом инженерных геодезических и геологических изысканий": "Высшее, 3+ года, знание НПА",
      "Главный специалист - геолог": "Высшее, 2+ года, знание изысканий"
    };
    return req[position] || "Высшее профессиональное, знание НПА по изысканиям";
  };

  // === ДАШБОРД (ЕСЛИ ПОЛЬЗОВАТЕЛЬ АВТОРИЗОВАН) ===
  if (user) {
    return (
      <div className="dashboard">
        <div className="header">
          <h1>Департамент инженерных изысканий</h1>
          <button onClick={handleLogout} className="logout">Выйти</button>
        </div>

        <div className="card">
          <h2>Привет, {user.name}!</h2>
          <p><strong>Роль:</strong> <span className={`role-${user.role}`}>{user.role.toUpperCase()}</span></p>
          <p><strong>Должность:</strong> {user.position || '—'}</p>
          <p><strong>Email:</strong> {user.email}</p>
        </div>

        <div className="section">
          <h3>Квалификационные требования:</h3>
          <p className="req">{getRequirements(user.position)}</p>
        </div>

        <div className="section">
          <h3>Твои задачи на сегодня:</h3>
          <ul className="tasks">
            {getTasks(user.role).map((task, i) => (
              <li key={i}>{task}</li>
            ))}
          </ul>
        </div>

        {/* === АДМИН-ПАНЕЛЬ (ТОЛЬКО ДЛЯ АДМИНА) === */}
        {user.role === 'admin' && (
          <div className="section">
            <button onClick={() => setShowAdmin(!showAdmin)} className="admin-toggle">
              {showAdmin ? 'Скрыть' : `Админ-панель: все сотрудники (${allUsers.length})`}
            </button>

            {showAdmin && (
              <div className="admin-list">
                <table>
                  <thead>
                    <tr>
                      <th>ID</th>
                      <th>Имя</th>
                      <th>Email</th>
                      <th>Роль</th>
                      <th>Должность</th>
                    </tr>
                  </thead>
                  <tbody>
                    {allUsers.map(u => (
                      <tr key={u.id}>
                        <td>{u.id}</td>
                        <td>{u.name}</td>
                        <td>{u.email}</td>
                        <td><span className={`role-${u.role}`}>{u.role}</span></td>
                        <td>{u.position || '—'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        )}

        <div className="footer">
          <p>© 2025 Департамент инженерных изысканий при Минстрой КР</p>
        </div>
      </div>
    );
  }

  // === СТРАНИЦА ВХОДА ===
  return (
    <div className="login-page">
      <div className="login-card">
        <h1>ДИИ</h1>
        <h2>Вход для сотрудников</h2>
        <form onSubmit={handleLogin}>
          <input
            type="email"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
          <input
            type="password"
            placeholder="Пароль"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <button type="submit" disabled={loading}>
            {loading ? 'Вход...' : 'Войти'}
          </button>
        </form>
        {error && <p className="error">{error}</p>}
        <p className="footer">© 2025 ДИИ</p>
      </div>
    </div>
  );
}

export default App;