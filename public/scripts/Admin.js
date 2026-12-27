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
        fetch('/api/authenticateAdmin')
            .then(response => {
                if (!response.ok) {
                    // Если пользователь не аутентифицирован, перенаправляем на главную страницу
                    window.location.href = '/public/CoinTracker.html';
                    return;
                }
                return response.json();
            })
            .then(data => {
                if (!data.is_admin){
                    window.location.href = '/public/User.html';
                }
                else{
                    document.getElementById('showAdminButtons').style.display = 'block';
                    document.getElementById('showAdminButtons2').style.display = 'block';
                    if (data.super_admin) {
                        document.getElementById('showSuperAdminButtons').style.display = 'block';
                        document.getElementById('showSuperAdminButtons2').style.display = 'block';
                    }
                    else{
                        document.getElementById('showSuperAdminButtons').style.display = 'none';
                        document.getElementById('showSuperAdminButtons2').style.display = 'none';
                    }
                }
            })
            .catch(error => {
                console.error("Ошибка при проверке аутентификации:", error);
                // В случае ошибки также перенаправляем на главную страницу
                window.location.href = '/public/CoinTracker.html';
            });
    }
});

new Vue({
    el: '#app',
    data: {
        isMouseDownOnModal: false,
        isMouseDownOnBackdrop: false,
        isBlockModalOpen: false,
        isUnBlockModalOpen: false,
        isAdminModalOpen: false,
        isUnAdminModalOpen: false,
        showAdminButtons: false,
        showSuperAdminButtons: false
    },
    methods: {
        showNotification(message, type) {
            const notification = document.createElement('div');
            notification.className = `notification ${type}`;
            notification.innerText = message;

            document.getElementById('notifications').appendChild(notification);
            notification.style.display = 'block';

            setTimeout(() => {
                notification.style.display = 'none';
                notification.remove();
            }, 3000);
        },
        handleMouseDown(event) {
            if (event.target === event.currentTarget) {
                this.isMouseDownOnBackdrop = true;
            }
        },
        handleMouseUp(event) {
            if (this.isMouseDownOnBackdrop && event.target === event.currentTarget) {
                if (this.isBlockModalOpen) {
                    this.closeBlockModal();
                } else if (this.isUnBlockModalOpen) {
                    this.closeUnBlockModal();
                } else if(this.isAdminModalOpen){
                    this.closeAdminModal();
                } else if(this.isUnAdminModalOpen){
                    this.closeUnAdminModal();
                }
            }
            this.isMouseDownOnBackdrop = false;
        },
        openBlockModal(){
            this.isBlockModalOpen = true;
        },
        submitBlockForm(){
            const email = document.getElementById('BlockEmailLogin').value;
            const reason = document.getElementById('BanReason').value;
            fetch('/BlockUser', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    reason: reason
                }),
            })
            .then(response => {
                if (!response.ok) {
                    return response.text().then(text => {
                        if (text.includes('Unauthorized')) {
                            window.location.href = '/public/CoinTracker.html';
                        } else if (text.includes('NotAdmin')) {
                            window.location.href = '/public/User.html';
                        } else if (text.includes('UserNotFound')) {
                            return this.showNotification('Пользователь не найден.', 'error');
                        } else if (text.includes('CannotBanSuperAdmin')) {
                            return this.showNotification('Вы не можете заблокировать супер админа', 'error');
                        } else if (text.includes('AdminCannotBanAdmin')) {
                            return this.showNotification('Вы не можете заблокировать админа', 'error');
                        } else if (text.includes('UserIsBanned')) {
                            return this.showNotification('Пользователь уже забанен.', 'error');
                        } else if (text.includes('InternalServerError')) {
                            return this.showNotification('Ошибка сервера!', 'error');
                        } else if (text.includes('Bad request')) {
                            return this.showNotification('Плохое соединение!', 'error');
                        } else {
                            return this.showNotification('Неизвестная ошибка. Попробуйте снова.', 'error');
                        }
                    });
                } else {
                    this.showNotification('Пользователь успешно забанен!.', 'success');
                    this.closeBlockModal();
                }
            })
            .catch((error) => {
                console.error('Ошибка:', error);
                this.showNotification('Ошибка входа. Попробуйте еще раз.', 'error');
            });
        },
        closeBlockModal(){
            this.isBlockModalOpen = false;
        },
        openUnBlockModal(){
            this.isUnBlockModalOpen = true;
        },
        submitUnBlockForm(){
            const email = document.getElementById('UnBlockEmailLogin').value;
            const reason = document.getElementById('UnBanReason').value;
            fetch('/UnBlockUser', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    reason: reason
                }),
            })
            .then(response => {
                if (!response.ok) {
                    return response.text().then(text => {
                        if (text.includes('Unauthorized')) {
                            window.location.href = '/public/CoinTracker.html';
                        } else if (text.includes('NotAdmin')) {
                            window.location.href = '/public/User.html';
                        } else if (text.includes('UserNotFound')) {
                            return this.showNotification('Пользователь не найден.', 'error');
                        } else if (text.includes('CannotUnBanSuperAdmin')) {
                            return this.showNotification('Вы не можете разблокировать супер админа', 'error');
                        } else if (text.includes('AdminCannotUnBanAdmin')) {
                            return this.showNotification('Вы не можете разблокировать админа', 'error');
                        } else if (text.includes('UserIsUnBanned')) {
                            return this.showNotification('Пользователь уже разбанен.', 'error');
                        } else if (text.includes('InternalServerError')) {
                            return this.showNotification('Ошибка сервера!', 'error');
                        } else if (text.includes('Bad request')) {
                            return this.showNotification('Плохое соединение!', 'error');
                        } else {
                            return this.showNotification('Неизвестная ошибка. Попробуйте снова.', 'error');
                        }
                    });
                } else {
                    this.showNotification('Пользователь успешно разбанен!', 'success');
                    this.closeUnBlockModal();
                }
            })
            .catch((error) => {
                console.error('Ошибка:', error);
                this.showNotification('Ошибка входа. Попробуйте еще раз.', 'error');
            });
        },
        closeUnBlockModal(){
            this.isUnBlockModalOpen = false;
        },
        openAdminModal(){
            this.isAdminModalOpen = true;
        },
        submitAdminForm(){
            const email = document.getElementById('AdminEmailLogin').value;
            const reason = document.getElementById('AdminAddReason').value;
            fetch('/AddAdmin', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    reason: reason
                }),
            })
            .then(response => {
                if (!response.ok) {
                    return response.text().then(text => {
                        if (text.includes('Unauthorized')) {
                            window.location.href = '/public/CoinTracker.html';
                        } else if (text.includes('NotAdmin')) {
                            window.location.href = '/public/User.html';
                        } else if (text.includes('NotSuperAdmin')) {
                            window.location.href = '/public/Admin.html';
                        } else if (text.includes('UserNotFound')) {
                            return this.showNotification('Пользователь не найден.', 'error');
                        } else if (text.includes('UserIsSuperAdmin')) {
                            return this.showNotification('Пользователь суперадмин', 'error');
                        } else if (text.includes('UserIsAdmin')) {
                            return this.showNotification('Пользователь уже админ', 'error');
                        } else if (text.includes('UserIsBanned')) {
                            return this.showNotification('Пользователь забанен', 'error');
                        } else if (text.includes('InternalServerError')) {
                            return this.showNotification('Ошибка сервера!', 'error');
                        } else if (text.includes('Bad request')) {
                            return this.showNotification('Плохое соединение!', 'error');
                        } else {
                            return this.showNotification('Неизвестная ошибка. Попробуйте снова.', 'error');
                        }
                    });
                } else {
                    this.showNotification('Пользователь успешно стал админом!.', 'success');
                    this.closeAdminModal();
                }
            })
            .catch((error) => {
                console.error('Ошибка:', error);
                this.showNotification('Ошибка входа. Попробуйте еще раз.', 'error');
            });
        },
        closeAdminModal(){
            this.isAdminModalOpen = false;
        },
        openUnAdminModal(){
            this.isUnAdminModalOpen = true;
        },
        submitUnAdminForm(){
            const email = document.getElementById('UnAdminEmailLogin').value;
            const reason = document.getElementById('AdminRemoveReason').value;
            fetch('/DeleteAdmin', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    reason: reason
                }),
            })
            .then(response => {
                if (!response.ok) {
                    return response.text().then(text => {
                        if (text.includes('Unauthorized')) {
                            window.location.href = '/public/CoinTracker.html';
                        } else if (text.includes('NotAdmin')) {
                            window.location.href = '/public/User.html';
                        } else if (text.includes('NotSuperAdmin')) {
                            window.location.href = '/public/Admin.html';
                        } else if (text.includes('UserNotFound')) {
                            return this.showNotification('Пользователь не найден.', 'error');
                        } else if (text.includes('UserIsSuperAdmin')) {
                            return this.showNotification('Пользователь суперадмин', 'error');
                        } else if (text.includes('UserIsNtAdmin')) {
                            return this.showNotification('Пользователь не является админом', 'error');
                        } else if (text.includes('InternalServerError')) {
                            return this.showNotification('Ошибка сервера!', 'error');
                        } else if (text.includes('Bad request')) {
                            return this.showNotification('Плохое соединение!', 'error');
                        } else {
                            return this.showNotification('Неизвестная ошибка. Попробуйте снова.', 'error');
                        }
                    });
                } else {
                    this.showNotification('Пользователь успешно стал админом!.', 'success');
                    this.closeAdminModal();
                }
            })
            .catch((error) => {
                console.error('Ошибка:', error);
                this.showNotification('Ошибка входа. Попробуйте еще раз.', 'error');
            });
        },
        closeUnAdminModal(){
            this.isUnAdminModalOpen = false;
        }
    },
    watch: {
        isBlockModalOpen(newValue) {
            this.$nextTick(() => {
                const modal = document.querySelector('.modal');
                if (modal) {
                    modal.style.visibility = newValue ? 'visible' : 'hidden';
                }
            });
        },
        isUnBlockModalOpen(newValue) {
            this.$nextTick(() => {
                const modal = document.querySelector('.modal');
                if (modal) {
                    modal.style.visibility = newValue ? 'visible' : 'hidden';
                }
            });
        },
        isAdminModalOpen(newValue) {
            this.$nextTick(() => {
                const modal = document.querySelector('.modal');
                if (modal) {
                    modal.style.visibility = newValue ? 'visible' : 'hidden';
                }
            });
        },
        isUnAdminModalOpen(newValue) {
            this.$nextTick(() => {
                const modal = document.querySelector('.modal');
                if (modal) {
                    modal.style.visibility = newValue ? 'visible' : 'hidden';
                }
            });
        }
    }
});
