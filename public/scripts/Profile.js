document.addEventListener('DOMContentLoaded', function() {
    // Переключение бокового меню
    document.getElementById('menuToggle').addEventListener('click', function() {
        const sidebar = document.getElementById('sidebar');
        sidebar.classList.toggle('active');
    });

    checkAuthenticationAndLoadCoins();
    document.addEventListener('click', function(event) {
        const sidebar = document.getElementById('sidebar');
        const menuToggle = document.getElementById('menuToggle');

        if (!sidebar.contains(event.target) && !menuToggle.contains(event.target)) {
            sidebar.classList.remove('active');
        }
    });

    function checkAuthenticationAndLoadCoins() {
        fetch('/api/authenticate')
            .then(response => {
                if (!response.ok) {
                    // Если пользователь не аутентифицирован, перенаправляем на главную страницу
                    window.location.href = '/public/CoinTracker.html';
                    return;
                }
                return response.json();
            })
            .then(data => {
                if (data && data.success) {
                    displayData(data);
                }
            })
            .catch(error => {
                console.error("Ошибка при проверке аутентификации:", error);
                // В случае ошибки также перенаправляем на главную страницу
                window.location.href = '/public/CoinTracker.html';
            });
    }

    function displayData(data) {
        document.getElementById('login').value = data.login || '';
        document.getElementById('email').value = data.email || '';
        const field = document.getElementById('telegram_id');
        const verified = Boolean(data.telegram_id);
        field.value = verified ? 'Подключён' : '';
        field.readOnly = verified;
        document.querySelector('#TgIdForm button[type=submit]').hidden = verified;
        document.getElementById('verification').hidden = verified;
        document.getElementById('bindingStatus').textContent = verified ? 'Telegram подтверждён. Прогнозы для сохранённых монет включены.' :
            data.telegram_pending ? 'Введите код из чата с ботом. Код действует 10 минут.' : 'Telegram пока не подтверждён. Рассылка отключена.';
    }

});

new Vue({
    el: '#app',
    data: {

    },
    methods: {
        showNotification(message, type) {
            const status = document.getElementById('bindingStatus');
            status.textContent = message;
            status.className = type;
            return;
        },
        async link(path, body) {
            try {
                const r = await fetch('/api/' + path, {
                    method:'POST', headers:{'Content-Type':'application/json'},
                    body:JSON.stringify(body)
                });
                if (r.status === 401) throw Error('Войдите в профиль заново.');
                if (r.status === 409) throw Error('ID занят или код уже запрошен. Срок кода 10 минут.');
                if (r.status === 403) throw Error('Код неверный, истёк или уже использован.');
                if (!r.ok) throw Error('Проверьте ID, код и доступность бота.');
                if (r.status === 202) {
                    this.showNotification('Введите код из чата с ботом. Код действует 10 минут.', 'success');
                } else {
                    document.getElementById('tgcode').value = '';
                    window.location.reload();
                }
            } catch (e) { this.showNotification(e.message,'error'); }
        },
        submitTgId() {
            return this.link('submitTgId',{telegram_id:document.getElementById('telegram_id').value.trim()});
        },
        confirmTg() {
            return this.link('confirmTelegramIdToken',{telegram_id_token:document.getElementById('tgcode').value.trim()});
        }
    }
});
