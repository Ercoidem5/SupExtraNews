import React, { useState, useEffect } from 'react'

// Получаем API URL из переменных окружения или используем дефолтный
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

function App() {
  const [news, setNews] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [filter, setFilter] = useState('all') // all, pending, approved, rejected
  const [sortBy, setSortBy] = useState('date') // date, status, id
  const [sortOrder, setSortOrder] = useState('desc') // asc, desc
  const [editingId, setEditingId] = useState(null)
  const [editText, setEditText] = useState('')
  const [editImage, setEditImage] = useState('')
  const [showAddForm, setShowAddForm] = useState(false)
  const [newText, setNewText] = useState('')
  const [newImage, setNewImage] = useState('')
  const [userInfo, setUserInfo] = useState(null)

  // Инициализация Telegram WebApp
  useEffect(() => {
    if (window.Telegram && window.Telegram.WebApp) {
      const tg = window.Telegram.WebApp
      tg.ready()
      tg.expand()

      // Получаем initData для аутентификации
      const initData = tg.initData || tg.initDataUnsafe?.query_id
      
      // Загружаем информацию о пользователе
      loadUserInfo(tg.initData)
    }
  }, [])

  const loadUserInfo = async (initData) => {
    try {
      const response = await fetch(`${API_URL}/api/auth`, {
        headers: {
          'X-Telegram-Init-Data': initData || ''
        }
      })
      
      if (response.ok) {
        const data = await response.json()
        setUserInfo(data)
      }
    } catch (err) {
      console.error('Failed to load user info:', err)
    }
  }

  const loadNews = async () => {
    try {
      setLoading(true)
      setError(null)
      
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      const url = `${API_URL}/api/news/sort?sortBy=${sortBy}&order=${sortOrder}`
      const response = await fetch(url, {
        headers: {
          'X-Telegram-Init-Data': initData || ''
        }
      })

      if (!response.ok) {
        throw new Error('Не удалось загрузить новости')
      }

      const data = await response.json()
      setNews(data)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadNews()
  }, [sortBy, sortOrder])

  const filteredNews = news.filter(item => {
    if (filter === 'all') return true
    return item.status === filter
  })

  const handleApprove = async (id) => {
    try {
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      const response = await fetch(`${API_URL}/api/news/${id}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Telegram-Init-Data': initData || ''
        },
        body: JSON.stringify({ action: 'approve' })
      })

      if (response.ok) {
        tg?.showAlert('Новость одобрена и опубликована')
        loadNews()
      } else {
        const data = await response.json()
        tg?.showAlert(`Ошибка: ${data.error}`)
      }
    } catch (err) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert(`Ошибка: ${err.message}`)
    }
  }

  const handleReject = async (id) => {
    try {
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      const response = await fetch(`${API_URL}/api/news/${id}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Telegram-Init-Data': initData || ''
        },
        body: JSON.stringify({ action: 'reject' })
      })

      if (response.ok) {
        tg?.showAlert('Новость отклонена')
        loadNews()
      } else {
        const data = await response.json()
        tg?.showAlert(`Ошибка: ${data.error}`)
      }
    } catch (err) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert(`Ошибка: ${err.message}`)
    }
  }

  const handleDelete = async (id) => {
    try {
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      if (!tg?.showConfirm('Вы уверены, что хотите удалить эту новость?')) {
        return
      }

      const response = await fetch(`${API_URL}/api/news/${id}`, {
        method: 'DELETE',
        headers: {
          'X-Telegram-Init-Data': initData || ''
        }
      })

      if (response.ok) {
        tg?.showAlert('Новость удалена')
        loadNews()
      } else {
        const data = await response.json()
        tg?.showAlert(`Ошибка: ${data.error}`)
      }
    } catch (err) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert(`Ошибка: ${err.message}`)
    }
  }

  const handleEdit = (item) => {
    setEditingId(item.id)
    setEditText(item.text)
    setEditImage(item.image || '')
  }

  const handleSaveEdit = async () => {
    try {
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      const response = await fetch(`${API_URL}/api/news/${editingId}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          'X-Telegram-Init-Data': initData || ''
        },
        body: JSON.stringify({
          text: editText,
          image: editImage
        })
      })

      if (response.ok) {
        tg?.showAlert('Новость обновлена')
        setEditingId(null)
        loadNews()
      } else {
        const data = await response.json()
        tg?.showAlert(`Ошибка: ${data.error}`)
      }
    } catch (err) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert(`Ошибка: ${err.message}`)
    }
  }

  const handleAddNews = async () => {
    if (!newText.trim()) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert('Введите текст новости')
      return
    }

    try {
      const tg = window.Telegram?.WebApp
      const initData = tg?.initData || ''
      
      const response = await fetch(`${API_URL}/api/news`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Telegram-Init-Data': initData || ''
        },
        body: JSON.stringify({
          text: newText,
          image: newImage
        })
      })

      if (response.ok) {
        tg?.showAlert('Новость создана')
        setNewText('')
        setNewImage('')
        setShowAddForm(false)
        loadNews()
      } else {
        const data = await response.json()
        tg?.showAlert(`Ошибка: ${data.error}`)
      }
    } catch (err) {
      const tg = window.Telegram?.WebApp
      tg?.showAlert(`Ошибка: ${err.message}`)
    }
  }

  const formatDate = (dateString) => {
    const date = new Date(dateString)
    return date.toLocaleString('ru-RU', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  const getStatusLabel = (status) => {
    const labels = {
      pending: '⏳ Ожидает',
      approved: '✅ Одобрено',
      rejected: '❌ Отклонено'
    }
    return labels[status] || status
  }

  return (
    <div className="container">
      <div className="header">
        <h1>📰 Управление новостями</h1>
        {userInfo && (
          <p>Пользователь: {userInfo.username || `ID: ${userInfo.user_id}`}</p>
        )}
      </div>

      {error && <div className="error">{error}</div>}

      <div className="filters">
        <button
          className={`filter-btn ${filter === 'all' ? 'active' : ''}`}
          onClick={() => setFilter('all')}
        >
          Все
        </button>
        <button
          className={`filter-btn ${filter === 'pending' ? 'active' : ''}`}
          onClick={() => setFilter('pending')}
        >
          Ожидают
        </button>
        <button
          className={`filter-btn ${filter === 'approved' ? 'active' : ''}`}
          onClick={() => setFilter('approved')}
        >
          Одобренные
        </button>
        <button
          className={`filter-btn ${filter === 'rejected' ? 'active' : ''}`}
          onClick={() => setFilter('rejected')}
        >
          Отклоненные
        </button>
      </div>

      <select
        className="sort-select"
        value={`${sortBy}-${sortOrder}`}
        onChange={(e) => {
          const [by, order] = e.target.value.split('-')
          setSortBy(by)
          setSortOrder(order)
        }}
      >
        <option value="date-desc">Дата (новые сначала)</option>
        <option value="date-asc">Дата (старые сначала)</option>
        <option value="status-asc">Статус (A-Z)</option>
        <option value="status-desc">Статус (Z-A)</option>
        <option value="id-desc">ID (по убыванию)</option>
        <option value="id-asc">ID (по возрастанию)</option>
      </select>

      {!showAddForm && (
        <button
          className="btn btn-primary btn-full"
          onClick={() => setShowAddForm(true)}
          style={{ marginBottom: '16px' }}
        >
          ➕ Добавить новость
        </button>
      )}

      {showAddForm && (
        <div className="edit-form">
          <h3 style={{ marginBottom: '16px' }}>Новая новость</h3>
          <div className="form-group">
            <label className="form-label">Текст новости *</label>
            <textarea
              className="form-textarea"
              value={newText}
              onChange={(e) => setNewText(e.target.value)}
              placeholder="Введите текст новости..."
            />
          </div>
          <div className="form-group">
            <label className="form-label">URL изображения (опционально)</label>
            <input
              className="form-input"
              type="url"
              value={newImage}
              onChange={(e) => setNewImage(e.target.value)}
              placeholder="https://example.com/image.jpg"
            />
          </div>
          <div className="modal-actions">
            <button className="btn btn-primary btn-full" onClick={handleAddNews}>
              Создать
            </button>
            <button
              className="btn btn-secondary btn-full"
              onClick={() => {
                setShowAddForm(false)
                setNewText('')
                setNewImage('')
              }}
            >
              Отмена
            </button>
          </div>
        </div>
      )}

      {loading ? (
        <div className="loading">Загрузка...</div>
      ) : filteredNews.length === 0 ? (
        <div className="empty">
          <div className="empty-icon">📭</div>
          <p>Новостей не найдено</p>
        </div>
      ) : (
        <div className="news-list">
          {filteredNews.map((item) => (
            <div key={item.id} className="news-card">
              {editingId === item.id ? (
                <div>
                  <div className="form-group">
                    <label className="form-label">Текст</label>
                    <textarea
                      className="form-textarea"
                      value={editText}
                      onChange={(e) => setEditText(e.target.value)}
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">URL изображения</label>
                    <input
                      className="form-input"
                      type="url"
                      value={editImage}
                      onChange={(e) => setEditImage(e.target.value)}
                    />
                  </div>
                  <div className="news-actions">
                    <button className="btn btn-primary btn-small" onClick={handleSaveEdit}>
                      Сохранить
                    </button>
                    <button
                      className="btn btn-secondary btn-small"
                      onClick={() => setEditingId(null)}
                    >
                      Отмена
                    </button>
                  </div>
                </div>
              ) : (
                <>
                  <div className="news-header">
                    <span className="news-id">#{item.id}</span>
                    <span className={`news-status ${item.status}`}>
                      {getStatusLabel(item.status)}
                    </span>
                  </div>
                  <div className="news-text">{item.text}</div>
                  {item.image && (
                    <img src={item.image} alt="News" className="news-image" />
                  )}
                  <div className="news-footer">
                    <span>{formatDate(item.created_at)}</span>
                    {item.source && <span>Источник: {item.source}</span>}
                  </div>
                  <div className="news-actions">
                    {item.status === 'pending' && (
                      <>
                        <button
                          className="btn btn-success btn-small"
                          onClick={() => handleApprove(item.id)}
                        >
                          ✅ Одобрить
                        </button>
                        <button
                          className="btn btn-danger btn-small"
                          onClick={() => handleReject(item.id)}
                        >
                          ❌ Отклонить
                        </button>
                      </>
                    )}
                    <button
                      className="btn btn-secondary btn-small"
                      onClick={() => handleEdit(item)}
                    >
                      ✏️ Редактировать
                    </button>
                    <button
                      className="btn btn-danger btn-small"
                      onClick={() => handleDelete(item.id)}
                    >
                      🗑️ Удалить
                    </button>
                  </div>
                </>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export default App

