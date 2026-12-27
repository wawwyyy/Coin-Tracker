let savedCoins = [];
let allSymbols = [];
let isTelegramConnected = false;

document.addEventListener('DOMContentLoaded', function() {
    document.getElementById('menuToggle').addEventListener('click', function() {
        const sidebar = document.getElementById('sidebar');
        sidebar.classList.toggle('active');
    });

    document.addEventListener('click', function(event) {
        const sidebar = document.getElementById('sidebar');
        const menuToggle = document.getElementById('menuToggle');

        if (!sidebar.contains(event.target) && !menuToggle.contains(event.target)) {
            sidebar.classList.remove('active');
        }
    });

    document.getElementById('searchInput').addEventListener('input', function() {
        const searchTerm = this.value.toLowerCase();
        findSymbols(searchTerm);
    });

    // --- ЛОГИКА ЗАКРЫТИЯ МОДАЛЬНОГО ОКНА ГРАФИКА ---
    const modal = document.getElementById('graphModal');
    const closeBtn = document.getElementById('closeModal');

    if (closeBtn) {
        closeBtn.addEventListener('click', () => {
            modal.classList.remove('active');
        });
    }

    if (modal) {
        modal.addEventListener('click', (e) => {
            // Закрываем, если кликнули по темному фону, а не по самому контенту окна
            if (e.target === modal) {
                modal.classList.remove('active');
            }
        });
    }
    // ------------------------------------------------

    Authenticate();
});

// Глобальная переменная для хранения текущего большого графика
let largeChartInstance = null;

// --- ФУНКЦИЯ ОТКРЫТИЯ БОЛЬШОГО ГРАФИКА ---
function openGraphModal(coinName, symbol) {
    const modal = document.getElementById('graphModal');
    const modalTitle = document.getElementById('modalCoinTitle');

    if (modalTitle) modalTitle.innerText = coinName;
    if (modal) modal.classList.add('active');

    // Подтягиваем больше данных для большого графика (например, 100 часов)
    fetch(`https://api.bybit.com/v5/market/kline?category=spot&symbol=${symbol}&interval=60&limit=100`)
        .then(res => res.json())
        .then(data => {
            if (data.retCode === 0 && data.result.list) {
                const klines = data.result.list.reverse();
                const labels = [];
                const prices = [];

                klines.forEach(k => {
                    const date = new Date(parseInt(k[0]));
                    // Добавляем день и месяц для наглядности на длинном графике
                    const dayMonth = `${date.getDate().toString().padStart(2, '0')}.${(date.getMonth()+1).toString().padStart(2, '0')}`;
                    const time = date.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
                    labels.push(`${dayMonth} ${time}`);
                    prices.push(parseFloat(k[4]));
                });

                const canvasElement = document.getElementById('largeGraphCanvas');
                if (!canvasElement) return;

                const ctx = canvasElement.getContext('2d');

                // ВАЖНО: Уничтожаем старый график перед отрисовкой нового
                if (largeChartInstance) {
                    largeChartInstance.destroy();
                }

                const first = prices[0];
                const last = prices[prices.length - 1];
                const color = last >= first ? '#00b894' : '#d63031';
                const bgColor = last >= first ? 'rgba(0, 184, 148, 0.2)' : 'rgba(214, 48, 49, 0.2)';

                largeChartInstance = new Chart(ctx, {
                    type: 'line',
                    data: {
                        labels: labels,
                        datasets: [{
                            label: 'Цена',
                            data: prices,
                            backgroundColor: bgColor,
                            borderColor: color,
                            borderWidth: 2,
                            fill: true,
                            pointRadius: 1, // Маленькие точки на большом графике
                            pointHoverRadius: 5,
                            tension: 0.1
                        }]
                    },
                    options: {
                        responsive: true,
                        maintainAspectRatio: false, // Позволяет графику растягиваться по высоте контейнера
                        plugins: {
                            legend: { display: false }
                        },
                        scales: {
                            y: {
                                beginAtZero: false,
                            },
                            x: {
                                display: true
                            }
                        }
                    }
                });
            }
        })
        .catch(err => console.error("Ошибка загрузки большого графика:", err));
}
// ----------------------------------------


function fetchAllSymbols() {
    fetch('/api/symbols')
        .then(async response => {
            const text = await response.text();
            if (!response.ok) {
                throw new Error(text);
            }
            return JSON.parse(text);
        })
        .then(data => {
            allSymbols = data;
            DisplaySymbolsOnLoad();

        })
        .catch(error => {
            console.error("Ошибка при загрузке монет (API недоступно):", error.message);
        });
}

function Authenticate() {
    fetch('/api/authenticate')
        .then(response => {
            if (!response.ok) {
                window.location.href = '/public/CoinTracker.html';
            }
            return response.json();
        })
        .then(authData => {
            if (authData && authData.success) {
                savedCoins = authData.coins || [];
                isTelegramConnected = authData.telegram_id !== "";

                if (authData.is_admin) {
                    document.getElementById('adminPanelLink').style.display = 'contents';
                    document.getElementById('adminPanelLink2').style.display = 'contents';
                }
                if (!isTelegramConnected) {
                    document.getElementById('warningMessage').style.display = 'inline-block';
                }
                fetchAllSymbols();
            } else {
                window.location.href = '/public/CoinTracker.html';
            }
        })
        .catch(error => {
            window.location.href = '/public/CoinTracker.html';
            console.error("Ошибка аутентификации:", error);
        });
}

const chartObserver = new IntersectionObserver((entries, observer) => {
    entries.forEach(entry => {
        if (entry.isIntersecting) {
            const canvas = entry.target;
            const symbol = canvas.dataset.symbol;
            createMiniChart(canvas);
            loadHistoricalData(symbol, canvas.id);
            observer.unobserve(canvas);
        }
    });
}, { rootMargin: '200px' });

function createMiniChart(canvas) {
        const ctx = canvas.getContext('2d');

        const chartData = {
            labels: [],
            datasets: [{
                data: [],
                backgroundColor: 'rgba(75, 192, 192, 0.2)',
                borderColor: 'rgba(75, 192, 192, 1)',
                borderWidth: 2,
                fill: true,
                pointRadius: 0,
                tension: 0.1
            }]
        };

        new Chart(ctx, {
            type: 'line',
            data: chartData,
            options: {
                responsive: true,
                plugins: {
                    legend: { display: false }
                },
                scales: {
                    y: {
                        beginAtZero: false, ticks: {color: "#c5dada", maxTicksLimit: 4},
                        title: { display: false }
                    },
                    x: { display: true, ticks: {color: "#c5dada", maxTicksLimit: 4, maxRotation: 0} }
                }
            }
        });

}

function loadHistoricalData(symbol, chartId) {
    fetch(`https://api.bybit.com/v5/market/kline?category=spot&symbol=${symbol}&interval=60&limit=24`)
        .then(res => res.json())
        .then(data => {
            if (data.retCode === 0 && data.result.list) {
                const klines = data.result.list.reverse();
                const labels = [];
                const prices = [];

                klines.forEach(k => {
                    const date = new Date(parseInt(k[0]));
                    labels.push(date.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'}));
                    prices.push(parseFloat(k[4]));
                });

                const chart = Chart.getChart(chartId);
                if (chart) {
                    chart.data.labels = labels;
                    chart.data.datasets[0].data = prices;

                    if (prices.length >= 2) {
                        const first = prices[0];
                        const last = prices[prices.length - 1];
                        const color = last >= first ? '#00b894' : '#d63031';
                        const bgColor = last >= first ? 'rgba(0, 184, 148, 0.1)' : 'rgba(214, 48, 49, 0.1)';

                        chart.data.datasets[0].borderColor = color;
                        chart.data.datasets[0].backgroundColor = bgColor;
                    }
                    chart.update();

                    const volatilityData = calculateVolatility(prices);

                    const canvasElement = document.getElementById(chartId);
                    if (canvasElement) {
                        const card = canvasElement.parentElement;
                        card.dataset.volatility = volatilityData.dailyVolatility;

                        let volBadge = card.querySelector('.vol-badge');
                        if (!volBadge) {
                            volBadge = document.createElement('p');
                            volBadge.className = 'vol-badge';
                            volBadge.style.fontSize = '12px';
                            volBadge.style.color = '#888';
                            volBadge.style.margin = '5px 0';
                            card.insertBefore(volBadge, canvasElement);
                        }
                        volBadge.textContent = `Волатильность: ${(volatilityData.dailyVolatility * 100).toFixed(2)}%`;
                    }
                }
            }
        })
        .catch(err => console.error("Ошибка загрузки истории графика:", err));
}

function DisplaySymbolsOnLoad() {
    const container = document.getElementById('symbols-container');
    chartObserver.disconnect();
    container.querySelectorAll("canvas").forEach(c => Chart.getChart(c)?.destroy());
    container.innerHTML = '';

    const processedSymbols = allSymbols.map(symbolData => {
        // Предполагается, что coinDictionary объявлен где-то в другом файле
        const coinName = typeof coinDictionary !== 'undefined' && coinDictionary[symbolData.symbol] ? coinDictionary[symbolData.symbol] : symbolData.symbol;
        return { ...symbolData, coinName };
    });

    const filteredSymbols = filterAndSortSymbolsOnLoad(processedSymbols);

    filteredSymbols.forEach(symbolData => {
        const isSaved = savedCoins.includes(symbolData.symbol);

        const buttonText = isSaved ? 'Убрать из сохранённых' : 'Сохранить';
        const button = document.createElement('button');
        button.textContent = buttonText;
        button.disabled = !isTelegramConnected;
        button.onclick = () => toggleSave(symbolData.symbol, !isSaved);

        const card = document.createElement('div');
        card.className = 'symbol-card';

        card.appendChild(button);

        const canvas = document.createElement('canvas');
        canvas.id = `chart-${symbolData.symbol}`;
        canvas.dataset.symbol = symbolData.symbol;

        // --- ВЕШАЕМ КЛИК ДЛЯ МОДАЛКИ НА МИНИ-ГРАФИК ---
        canvas.addEventListener('click', () => {
            openGraphModal(symbolData.coinName, symbolData.symbol);
        });

        card.appendChild(canvas);

        const title = document.createElement('h3');
        title.textContent = symbolData.coinName;
        card.appendChild(title);

        const price = document.createElement('p');
        price.className = 'coin-price';
        price.dataset.symbol = symbolData.symbol;
        price.textContent = `Цена: ${symbolData.price}`;
        card.appendChild(price);

        container.appendChild(card);

        chartObserver.observe(canvas);
    });
}

function filterAndSortSymbolsOnLoad(symbols) {
    const savedCoinsSorted = symbols.filter(symbolData => savedCoins.includes(symbolData.symbol))
                                     .sort((a, b) => a.coinName.localeCompare(b.coinName));

    const unsavedCoinsSorted = symbols.filter(symbolData => !savedCoins.includes(symbolData.symbol))
                                       .sort((a, b) => a.coinName.localeCompare(b.coinName));

    return [...savedCoinsSorted, ...unsavedCoinsSorted];
}

const updateInterval = 10000;

function fetchCurrentPrices() {
    fetch('/api/currentPrices')
        .then(async response => {
            const text = await response.text();
            if (!response.ok) {
                throw new Error(text);
            }
            return JSON.parse(text);
        })
        .then(data => {
            data.forEach(symbolData => {
                const priceElement = document.querySelector(`.coin-price[data-symbol="${symbolData.symbol}"]`);
                if (priceElement) {
                    priceElement.textContent = `Цена: ${symbolData.price}`;
                }
            });
            const sortOption = document.getElementById('sort-options').value;
            if ((sortOption === 'price-desc') || (sortOption === 'price-asc')) {
                sortCoins(sortOption);
            }
        })
        .catch(error => {
            console.error("Ошибка при обновлении цен:", error.message);
        });
}

setInterval(fetchCurrentPrices, updateInterval);

function toggleSave(coinSymbol) {
    const isSaving = savedCoins.includes(coinSymbol);
    const url = isSaving ? '/api/removeCoin' : '/api/saveCoin';
    const symbol = typeof reverseCoinDictionary !== 'undefined' ? (reverseCoinDictionary[coinSymbol] || coinSymbol) : coinSymbol;

    fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ symbol })
    })
    .then(response => {
        if (response.ok) {
            const container = document.getElementById('symbols-container');
            const card = Array.from(container.getElementsByClassName('symbol-card'))
                              .find(card => card.querySelector('h3').textContent === (typeof coinDictionary !== 'undefined' ? coinDictionary[coinSymbol] : coinSymbol));

            if (isSaving) {
                savedCoins = savedCoins.filter(coin => coin !== coinSymbol);
                container.appendChild(card);
                const button = card.querySelector('button');
                button.textContent = 'Сохранить';
            } else {
                savedCoins.push(coinSymbol);
                container.appendChild(card);
                const button = card.querySelector('button');
                button.textContent = 'Убрать из сохранённых';
            }
        } else {
            return response.text().then(text => {
                if (text.includes('Unauthorized')) {
                    window.location.href = '/public/CoinTracker.html';
                } else {
                    console.error("Ошибка при сохранении монеты:", response.statusText);
                }
            });
        }
        const sortOption = document.getElementById('sort-options').value;
        sortCoins(sortOption);
    })
    .catch(error => {
        console.error("Ошибка при сохранении монеты:", error);
    });
}

function sortCoins(sortOption) {
    const container = document.getElementById('symbols-container');
    const cards = Array.from(container.getElementsByClassName('symbol-card'));

    if (cards.length === 0) return;

    const symbolsData = cards.map(card => {
        const coinName = card.querySelector('h3').textContent.trim();
        const priceText = card.querySelector('.coin-price').textContent.replace('Цена: ', '').trim();
        const price = parseFloat(priceText.replace(/[$,]/g, '').trim());

        const buttonText = card.querySelector('button').textContent.trim();
        const isSavedd = buttonText === 'Убрать из сохранённых';

        const volatility = parseFloat(card.dataset.volatility || 0);

        return { card, coinName, isSavedd, price, volatility };
    });

    symbolsData.sort((a, b) => {
        if (sortOption === 'alphabetical') {
            if (a.isSavedd && !b.isSavedd) return -1;
            if (!a.isSavedd && b.isSavedd) return 1;

            const aStartsWithDigit = /^\d/.test(a.coinName);
            const bStartsWithDigit = /^\d/.test(b.coinName);

            if (aStartsWithDigit && !bStartsWithDigit) return -1;
            if (!aStartsWithDigit && bStartsWithDigit) return 1;

            return a.coinName.trim().toLowerCase().localeCompare(b.coinName.trim().toLowerCase());
        } else if (sortOption === 'price-desc') {
            return b.price - a.price;
        } else if (sortOption === 'price-asc') {
            return a.price - b.price;
        } else if (sortOption === 'volatility-desc') {
            return b.volatility - a.volatility;
        }
    });

    symbolsData.forEach(item => container.appendChild(item.card));
}

function findSymbols(searchTerm) {
    const container = document.getElementById('symbols-container');
    const symbols = Array.from(container.getElementsByClassName('symbol-card'));

    symbols.forEach(symbolCard => {
        const coinName = symbolCard.querySelector('h3').textContent.toLowerCase();
        if (coinName.includes(searchTerm)) {
            symbolCard.style.display = 'block';
        } else {
            symbolCard.style.display = 'none';
        }
    });
}

const channel = new BroadcastChannel('auth_channel');

channel.onmessage = (event) => {
    if (event.data === 'logout') {
        window.location.href = '/public/CoinTracker.html';
    }
};

new Vue({
    el: '#app',
    data: {
        isMouseDownOnModal: false,
        isMouseDownOnBackdrop: false,
        isExitModalOpen: false,
        messages: [],
        userInput: '',
        isChatbotVisible: false,
        messageHistory: []
    },
    methods: {
        handleMouseDown(event) {
            if (event.target === event.currentTarget) {
                this.isMouseDownOnBackdrop = true;
            }
        },
        handleMouseUp(event) {
            if (this.isMouseDownOnBackdrop && event.target === event.currentTarget) {
                    this.closeExitModal();
            }
            this.isMouseDownOnBackdrop = false;
        },
        openExitModal() {
            this.isExitModalOpen = true;
        },
        submitExitForm() {
            fetch('/api/logout', {
                method: 'POST',
            })
            .then(response => {
                if (response.ok) {
                    channel.postMessage('logout');
                    window.location.href = '/public/CoinTracker.html';
                }
            })
        },
        closeExitModal() {
            this.isExitModalOpen = false;
        },
        toggleChatbot() {
            this.isChatbotVisible = !this.isChatbotVisible;
        },
        sendMessage() {
            if (this.userInput.trim() === '') return;

            const userMessage = this.userInput;
            this.userInput = '';

            this.messages.push({ id: Date.now(), text: userMessage, user: true });
            this.messageHistory.push(`Пользователь: ${userMessage}`);

            this.getBotResponse(userMessage, this.messageHistory)
                .then(botResponse => {
                    this.messages.push({ id: Date.now() + 1, text: botResponse.response, user: false });
                    this.messageHistory.push(`Бот: ${botResponse.response}`);
                    this.$nextTick(() => {
                        this.$refs.messages.scrollTop = this.$refs.messages.scrollHeight;
                    });
                })
                .catch(error => console.error('Ошибка:', error));
        },
        getBotResponse(input, history) {
            return fetch('/api/gemini', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ input: input, history: history })
            })
            .then(response => {
                if (!response.ok) throw new Error("Server error");
                return response.json();
            });
        }
    },
    watch: {
        isExitModalOpen(newValue) {
            this.$nextTick(() => {
                const modal = document.querySelector('.modal');
                if (modal) {
                    modal.style.visibility = newValue ? 'visible' : 'hidden';
                }
            });
        },
    }
});

// --- ФУНКЦИИ ОТ ЗАКАЗЧИКА ---

function calculateVolatility(prices) {
    if (prices.length < 2) return { dailyVolatility: 0, annualVolatility: 0 };

    const returns = [];
    for (let i = 1; i < prices.length; i++) {
        returns.push(Math.log(prices[i] / prices[i - 1]));
    }
    const n = returns.length;
    const mean = returns.reduce((sum, r) => sum + r, 0) / n;
    const sqDiff = returns.reduce((sum, r) => sum + Math.pow(r - mean, 2), 0);

    const variance = (n - 1) > 0 ? (sqDiff / (n - 1)) : 0;
    const dailyVol = Math.sqrt(variance);
    const annualVol = dailyVol * Math.sqrt(252);

    return {
        dailyVolatility: dailyVol,
        annualVolatility: annualVol
    };
}

function riskReward(entry, tp, sl, winRate) {
    const profit = tp - entry;
    const loss = entry - sl;
    const rr = loss !== 0 ? profit / loss : 0;
    const ev = (winRate * profit) - ((1 - winRate) * loss);
    return { riskRewardRatio: rr, expectedValue: ev };
}

const coinDictionary = {
    "OPUSDC": "Opium USD Coin",
    "IMXUSDT": "Immutable X Tether",
    "DASHUSDT": "Dash Tether",
    "EXVGUSDT": "Evergreen Tether",
    "BCHUSDT": "Bitcoin Cash Tether",
    "GOATUSDT": "Goat Tether",
    "COREUSDT": "Core Tether",
    "HFTUSDT": "HFT Tether",
    "COQUSDT": "Coq Tether",
    "MEUSDT": "Metaverse Tether",
    "PIRATEUSDT": "Pirate Tether",
    "PENDLEUSDT": "Pendle Tether",
    "FARUSDT": "FAR Tether",
    "VPRUSDT": "Vapor Tether",
    "PEPEUSDC": "Pepe USD Coin",
    "ADAUSDC": "Cardano USD Coin",
    "TONEUR": "Tonic Euro",
    "AARKUSDT": "Aark Tether",
    "DAPPUSDT": "DApp Tether",
    "ATOMUSDT": "Cosmos Tether",
    "DOGSEUR": "Dogecoin Euro",
    "BCHUSDC": "Bitcoin Cash USD Coin",
    "MNTUSDC": "MNT USD Coin",
    "USDDUSDT": "USDD Tether",
    "SENDUSDT": "Send Tether",
    "BTCUSDC": "Bitcoin USD Coin",
    "FUSDT": "FUSDT",
    "BEAMUSDT": "Beam Tether",
    "ESEUSDT": "ESE Tether",
    "HOTUSDT": "Holo Tether",
    "XLMUSDT": "Stellar Tether",
    "KCSUSDT": "KuCoin Shares Tether",
    "WIFUSDC": "Wifey USD Coin",
    "FLRUSDT": "Flare Tether",
    "MVLUSDT": "MVL Tether",
    "CARVUSDT": "Carve Tether",
    "FIREUSDT": "Fire Tether",
    "AVAUSDT": "Avalanche Tether",
    "SWELLUSDC": "Swell USD Coin",
    "GGUSDT": "GG Tether",
    "NFTUSDT": "NFT Tether",
    "ZETAUSDT": "Zeta Tether",
    "WLDEUR": "WLD Euro",
    "MNRYUSDT": "Mnry Tether",
    "MEEUSDT": "Mee Tether",
    "IOUSDT": "IO Tether",
    "DOGEEUR": "Dogecoin Euro",
    "EGP1USDT": "EGP1 Tether",
    "BCUTUSDT": "BCUT Tether",
    "XECUSDT": "eCash Tether",
    "SSVUSDT": "SSV Tether",
    "WBTCBTC": "Wrapped Bitcoin",
    "TWTUSDT": "Trust Wallet Token Tether",
    "BTCBRL": "Bitcoin BRL",
    "OMNIUSDT": "Omni Tether",
    "RATSUSDT": "Rats Tether",
    "CTAUSDT": "CTA Tether",
    "AVAXEUR": "Avalanche Euro",
    "CATBNBUSDT": "Cat BNB Tether",
    "MAGICUSDT": "Magic Tether",
    "BOBAUSDT": "Boba Tether",
    "PYTHUSDT": "Pyth Tether",
    "ENSUSDT": "ENS Tether",
    "AEGUSDT": "AEG Tether",
    "PUFFUSDT": "Puff Token",
    "DOGSUSDT": "Dogecoin",
    "TOKENUSDT": "Generic Token",
    "SEORUSDT": "Seor",
    "XARUSDT": "Xar",
    "UXLINKUSDT": "UX Link",
    "ZENDUSDT": "Zend",
    "WLDUSDT": "World Token",
    "INTERUSDT": "Inter",
    "EVERYUSDT": "Every",
    "CHRPUSDT": "Chirp",
    "PSTAKEUSDT": "PStake",
    "PUMLXUSDT": "PumLX",
    "ONDOEUR": "Ondo Euro",
    "DOTUSDC": "Polkadot",
    "NOTUSDC": "Not",
    "ALGOUSDT": "Algorand",
    "ALCHUSDT": "Alchemist",
    "JTOUSDT": "JTO",
    "SUNDOGUSDT": "Sun Dog",
    "FETUSDC": "Fetch",
    "GALAUSDT": "Gala",
    "KASUSDC": "Kas",
    "DRIFTUSDT": "Drift",
    "TUSDUSDT": "TrueUSD",
    "ACSUSDT": "ACS",
    "ACAUSDT": "ACA",
    "DBRUSDT": "DBR",
    "BOMEUSDT": "Bome",
    "MONUSDT": "Mon",
    "TIAUSDT": "TIA",
    "KONUSDT": "KON",
    "SANDUSDT": "Sandbox",
    "SOLUSDC": "Solana",
    "MANABTC": "Mana",
    "XETAUSDT": "Xeta",
    "ETHTRY": "Ethereum TRY",
    "GUSDT": "G",
    "DLCUSDT": "DLC",
    "ZIGUSDT": "Zig",
    "AFGUSDT": "AFG",
    "NEXTUSDT": "Next",
    "ENJUSDT": "Enjin Coin",
    "LDOUSDC": "Lido",
    "TENETUSDT": "Tenet",
    "SAROSUSDT": "Saros",
    "MAKUSDT": "MAK",
    "GALFTUSDT": "GalFT",
    "TRUMPUSDC": "Trump USDC",
    "PTCUSDT": "PTC",
    "BUBBLEUSDT": "Bubble",
    "KDAUSDT": "Kadena",
    "AVAXUSDT": "Avalanche",
    "HFTUSDC": "HFT",
    "IRLUSDT": "IRL",
    "BRETTUSDT": "Brett",
    "AXLUSDT": "AXL",
    "MOJOUSDT": "Mojo",
    "FETUSDT": "FET",
    "DEEPUSDT": "Deep",
    "CBXUSDT": "CBX",
    "STATUSDT": "Status",
    "ZILUSDT": "Zilliqa",
    "KCALUSDT": "KCAL",
    "BICOUSDT": "Biconomy",
    "ORTUSDT": "ORT",
    "ZECUSDT": "Zcash",
    "KASTAUSDT": "Kasta",
    "HVHUSDT": "HVH",
    "CTTUSDT": "CTT",
    "TRUMPUSDT": "Trump USDT",
    "ONEUSDT": "One",
    "NGLUSDT": "NGL",
    "SWELLUSDT": "Swell",
    "NYANUSDT": "Nyan",
    "ZRCUSDT": "ZRC",
    "COMPUSDT": "Compound",
    "SVLUSDT": "SVL",
    "CRVUSDT": "Curve",
    "SOLVUSDT": "SOLV",
    "NAVXUSDT": "NAVX",
    "AEVOUSDT": "AEVO",
    "LUNAUSDT": "Luna",
    "USDCEUR": "USDC Euro",
    "JEFFUSDT": "Jeff",
    "ONDOUSDT": "Ondo",
    "HPOS10IUSDT": "HPOS10I",
    "ELIXUSDT": "Elixir",
    "NAKAUSDT": "Naka",
    "XRPEUR": "XRP к евро",
    "DMAILUSDT": "DMAIL к USDT",
    "ZRXUSDT": "ZRX к USDT",
    "USDEUSDT": "USD к USDT",
    "XTERUSDT": "XTER к USDT",
    "PRCLUSDT": "PRCL к USDT",
    "THNUSDT": "THN к USDT",
    "EVERUSDT": "EVER к USDT",
    "XUSDT": "X к USDT",
    "GSTUSDT": "GST к USDT",
    "MOGUSDT": "MOG к USDT",
    "PAXGUSDT": "PAXG к USDT",
    "APRSUSDT": "APRS к USDT",
    "ANIMEUSDT": "ANIME к USDT",
    "WBTCUSDT": "WBTC к USDT",
    "SOLBTC": "SOL к BTC",
    "DOP1USDT": "DOP1 к USDT",
    "VEXTUSDT": "VEXT к USDT",
    "VPADUSDT": "VPAD к USDT",
    "ZEREBROUSDT": "ZEREBRO к USDT",
    "AEROUSDT": "AERO к USDT",
    "SOLOUSDT": "SOLO к USDT",
    "TAVAUSDT": "TAVA к USDT",
    "L3USDT": "L3 к USDT",
    "GENEUSDT": "GENE к USDT",
    "DOTUSDT": "DOT к USDT",
    "XCADUSDT": "XCAD к USDT",
    "CAPSUSDT": "CAPS к USDT",
    "BONKUSDT": "BONK к USDT",
    "FILUSDC": "FIL к USDC",
    "WOOUSDT": "WOO к USDT",
    "GCAKEUSDT": "GCAKE к USDT",
    "BANUSDT": "BAN к USDT",
    "BBLUSDT": "BBL к USDT",
    "AIXBTUSDT": "AIX к BTC",
    "SPXUSDT": "SPX к USDT",
    "FLOKIUSDC": "FLOKI к USDC",
    "SERAPHUSDT": "SERAPH к USDT",
    "RAINUSDT": "RAIN к USDT",
    "VELOUSDT": "VELO к USDT",
    "NRNUSDT": "NRN к USDT",
    "LTCBTC": "LTC к BTC",
    "XDCUSDT": "XDC к USDT",
    "SISUSDT": "SIS к USDT",
    "SAFEUSDT": "SAFE к USDT",
    "MYRIAUSDT": "MYRIA к USDT",
    "BTCEUR": "BTC к евро",
    "FXSUSDT": "FXS к USDT",
    "COOKUSDT": "COOK к USDT",
    "CAKEUSDT": "CAKE к USDT",
    "BABYDOGEUSDT": "BABYDOGE к USDT",
    "JSTUSDT": "JST к USDT",
    "WWYUSDT": "WWY к USDT",
    "USDTBRL": "USDT/BRL",
    "ZAPUSDT": "ZAP к USDT",
    "SQDUSDT": "SQD к USDT",
    "ZENUSDT": "ZEN к USDT",
    "TAPUSDT": "TAP",
    "VINUUSDT": "VINU",
    "NUTSUSDT": "NUTS",
    "TONUSDC": "TON",
    "TOMIUSDT": "TOMI",
    "LGXUSDT": "LGX",
    "XTZUSDT": "XTZ",
    "ICPUSDC": "ICP",
    "RVNUSDT": "RVN",
    "CATIEUR": "CATI",
    "VRAUSDT": "VRA",
    "PTUUSDT": "PTU",
    "GMRXUSDT": "GMRX",
    "BNTUSDT": "BNT",
    "TNSRUSDT": "TNSR",
    "BTCTRY": "BTC",
    "MANAUSDT": "MANA",
    "LUNCUSDC": "LUNC",
    "MBSUSDT": "MBS",
    "BTC3LUSDT": "BTC3L",
    "CATIUSDC": "CATI",
    "LAVAUSDT": "LAVA",
    "UNIUSDC": "UNI",
    "MAVIAUSDT": "MAVIA",
    "OBTUSDT": "OBT",
    "KUBUSDT": "KUB",
    "ZKLUSDT": "ZKL",
    "LADYSUSDT": "LADYS",
    "TOSHIUSDT": "TOSHI",
    "JUVUSDT": "JUV",
    "USDTBRZ": "USDT BRZ",
    "1INCHUSDT": "1INCH",
    "ATOMUSDC": "ATOM",
    "QNTUSDT": "QNT",
    "RENUSDT": "REN",
    "SQTUSDT": "SQT",
    "MOVEUSDT": "MOVE",
    "METHETH": "METH",
    "ALGOBTC": "ALGO",
    "FILUSDT": "FIL",
    "PORT3USDT": "PORT3",
    "XRPUSDT": "XRP",
    "ETHUSDC": "ETH",
    "KARATEUSDT": "KARATE",
    "ARUSDT": "AR",
    "USDTEUR": "USDT EUR",
    "PURSEUSDT": "PURSE",
    "DOGEUSDC": "DOGE",
    "LINKUSDT": "LINK",
    "LUNAIUSDT": "LUNAI",
    "EGLDUSDT": "EGLD",
    "ETHUSDT": "ETH",
    "BATUSDT": "BAT",
    "JASMYUSDC": "JASMY",
    "OASUSDT": "OAS",
    "BTCPLN": "BTC PLN",
    "DGBUSDT": "DGB",
    "STRKUSDC": "STRK",
    "RACAUSDT": "RACA",
    "ACHUSDT": "ACH",
    "USDEUSDC": "USDE",
    "NEIROUSDT": "NEIRO",
    "TRCUSDT": "TRC",
    "LUCEUSDT": "LUCE",
    "NYMUSDT": "NYM",
    "ZROUSDC": "ZRO",
    "ARTYUSDT": "ARTY",
    "XRPUSDC": "XRP",
    "COOKIEUSDT": "COOKIE",
    "HMSTRUSDT": "HMSTR",
    "SMILEUSDT": "SMILE",
    "ENAEUR": "ENA",
    "PORTALUSDT": "PORTAL",
    "BTCUSDT": "BTC",
    "STRKUSDT": "STRK",
    "JASMYUSDT": "JASMY",
    "ETHDAI": "ETH DAI",
    "WLKNUSDT": "WLKN",
    "MEWUSDC": "MEW",
    "APEUSDC": "APE",
    "FLOWUSDT": "FLOW",
    "BRETTUSDC": "BRETT",
    "LEVERUSDT": "LEVER",
    "XIONUSDT": "XION",
    "ARKMUSDT": "ARKM",
    "SONUSDT": "SON",
    "NIBIUSDT": "NIBI",
    "ALTUSDT": "ALT",
    "FORTUSDT": "FORT",
    "TRXUSDT": "TRX",
    "PINEYEUSDT": "PINEYE",
    "MOVRUSDT": "MOVR",
    "LMWRUSDT": "LMWR",
    "GRTUSDT": "GRT",
    "TRXUSDC": "TRX",
    "AGLDUSDT": "AGLD",
    "HMSTRUSDC": "HMSTR",
    "XAIUSDT": "XAI",
    "SIDUSUSDT": "SIDUS",
    "A8USDT": "A8",
    "AKIUSDT": "AKI",
    "PLUMEUSDT": "PLUME",
    "BBUSDT": "BB",
    "ETHPLN": "ETH PLN",
    "MLKUSDT": "MLK",
    "DOTBTC": "DOT BTC",
    "ZKJUSDT": "ZKJ",
    "DICEUSDT": "DICE",
    "THRUSTUSDT": "THRUST",
    "ZENTUSDT": "ZENT",
    "GMTUSDC": "GMT",
    "FMCUSDT": "FMC",
    "IDUSDT": "ID",
    "USDCBRL": "USDC BRL",
    "NSUSDT": "NS",
    "PUFFERUSDT": "PUFFER",
    "ICPUSDT": "ICP",
    "SUSHIUSDT": "SUSHI",
    "PBUXUSDT": "PBUX",
    "BRAWLUSDT": "BRAWL",
    "ZEROUSDT": "ZERO",
    "TURBOSUSDT": "TURBO",
    "MANAUSDC": "MANA",
    "G3USDT": "G3",
    "MXMUSDT": "MXM",
    "SAILUSDT": "SAIL",
    "QTUMUSDT": "QTUM",
    "SLPUSDT": "SLP",
    "XAVAUSDT": "XAVA",
    "MVUSDT": "MV",
    "PIPUSDT": "PIP",
    "RENDERUSDT": "RENDER",
    "BBSOLUSDC": "BBSOL",
    "KMONUSDT": "KMON",
    "ODOSUSDT": "ODO",
    "CSPRUSDT": "CSPR",
    "CPOOLUSDT": "CPOOL",
    "SOCIALUSDT": "SOCIAL",
    "XLMUSDC": "XLM",
    "KAVAUSDT": "KAVA",
    "SOSOUSDT": "SOSO",
    "NEONUSDT": "NEON",
    "ORDIUSDT": "ORDI",
    "HATUSDT": "HAT",
    "MNTUSDT": "MNT",
    "ARBUSDC": "ARB",
    "SOLEUR": "SOLO",
    "SDUSDT": "SD",
    "HBARUSDT": "HBAR",
    "VICUSDT": "VIC",
    "POLUSDT": "POL",
    "BLASTUSDT": "BLAST",
    "FLOKIUSDT": "FLOKI",
    "UMAUSDT": "UMA",
    "KROUSDT": "KRO",
    "SQRUSDT": "SQR",
    "PPTUSDT": "PPT",
    "BLURUSDT": "BLUR",
    "CBKUSDT": "CBK",
    "NEARUSDC": "NEAR",
    "SHIBEUR": "SHIB",
    "XRPBTC": "XRP",
    "APEUSDT": "APE",
    "WEMIXUSDT": "WEMIX",
    "CLOUDUSDT": "CLOUD",
    "BTCBRZ": "BTC",
    "FLUIDUSDT": "FLUID",
    "ZKFUSDT": "ZKF",
    "RPLUSDT": "RPLUS",
    "CYBERUSDT": "CYBER",
    "SUNUSDT": "SUN",
    "3PUSDT": "3P",
    "JUSDT": "JU",
    "AURORAUSDT": "AURORA",
    "CGPTUSDT": "CGPT",
    "THETAUSDT": "THETA",
    "TRVLUSDT": "TRVL",
    "LINKUSDC": "LINK",
    "PEOPLEUSDT": "PEOPLE",
    "GSTSUSDT": "GSTS",
    "CHZUSDC": "CHZ",
    "PEPEEUR": "PEPE",
    "GSWIFTUSDT": "GSWIFT",
    "HTXUSDT": "HTX",
    "ETCUSDT": "ETC",
    "MYROUSDT": "MYRO",
    "EGOUSDT": "EGO",
    "GTAIUSDT": "GTAI",
    "USTCUSDT": "UST",
    "FIDAUSDT": "FIDA",
    "SHIBUSDT": "SHIB",
    "VIRTUALUSDT": "VIRTUAL",
    "AIOZUSDT": "AIOZ",
    "USDTTRY": "USDT",
    "MORPHOUSDT": "MORPHO",
    "XYMUSDT": "XYM",
    "STOPUSDT": "STOP",
    "TUSDT": "TU",
    "COTUSDT": "COT",
    "SUIUSDC": "SUI",
    "CELOUSDT": "CELO",
    "SANDUSDC": "SAND",
    "SOLUSDE": "SOL",
    "DYMUSDT": "DYM",
    "BOBUSDT": "BOB",
    "C98USDT": "C98",
    "USDCUSDT": "USDC",
    "VELARUSDT": "VELAR",
    "NEXOUSDT": "NEXO",
    "TIMEUSDT": "TIME",
    "STREAMUSDT": "STREAM",
    "MKRUSDT": "MKR",
    "AFCUSDT": "AFC",
    "POPCATUSDT": "POPCAT",
    "MINAUSDT": "MINA",
    "MEMEFIUSDT": "MEMEFI",
    "DSRUNUSDT": "DSRUN",
    "INJUSDC": "INJ",
    "SCRUSDT": "SCR",
    "SEILORUSDT": "SEILOR",
    "CUSDUSDT": "CUSD",
    "CHILLGUYUSDT": "CHILLGUY",
    "SHRAPUSDT": "SHRAP",
    "STETHUSDT": "STETH",
    "RSS3USDT": "RSS3",
    "BTCUSDE": "BTC",
    "SUIUSDT": "SUI",
    "ETHWUSDT": "ETHW",
    "AXSUSDT": "AXS",
    "JUPUSDT": "JUP",
    "NESSUSDT": "NESS",
    "POKTUSDT": "POKT",
    "HOOKUSDT": "HOOK",
    "FOXYUSDT": "FOXY",
    "ETH3SUSDT": "ETH3S",
    "ZEXUSDT": "ZEX",
    "ROOTUSDT": "ROOT",
    "GALAXISUSDT": "GALAXIS",
    "USDYUSDT": "USDY",
    "WEETHETH": "WEETH",
    "SCRTUSDT": "SCRT",
    "PNUTUSDT": "PNUT",
    "DOMEUSDT": "DOME",
    "ETHBRL": "ETH",
    "NEARUSDT": "NEAR",
    "OMGUSDT": "OMG",
    "PLTUSDT": "PLT",
    "MSTARUSDT": "MSTAR",
    "CTCUSDT": "CTC",
    "DEFIUSDT": "DEFI",
    "PSGUSDT": "PSG",
    "HNTUSDT": "HNT",
    "ZKUSDC": "ZK",
    "INJUSDT": "INJ",
    "1SOLUSDT": "1SOL",
    "APPUSDT": "APP",
    "BBSOLUSDT": "BBSOL",
    "OBXUSDT": "OBX",
    "METHUSDT": "METH",
    "MAJORUSDT": "MAJOR",
    "SOLUSDT": "SOL",
    "LUNCUSDT": "LUNC",
    "STGUSDT": "STG",
    "WENUSDT": "WEN",
    "APEXUSDC": "APEX",
    "DAIUSDT": "DAI",
    "MCRTUSDT": "MCRT",
    "MNTBTC": "MNT",
    "YFIUSDT": "YFI",
    "GUMMYUSDT": "GUMMY",
    "LRCUSDT": "LRC",
    "BNBUSDC": "BNB",
    "CATSUSDT": "CATS",
    "BBSOLSOL": "BBSOL",
    "TAIUSDT": "TAI",
    "MEWUSDT": "MEW",
    "BTTUSDT": "BTT",
    "MASAUSDT": "MASA",
    "MEMEUSDT": "MEME",
    "KAIAUSDT": "KAIA",
    "CHZUSDT": "CHZ",
    "TIAUSDC": "TIA",
    "SATSUSDT": "SATS",
    "GPSUSDT": "GPS",
    "BONKUSDC": "BONK",
    "UNIUSDT": "UNI",
    "WIFUSDT": "WIF",
    "MCGUSDT": "MCG",
    "QORPOUSDT": "QORPO",
    "PYUSDUSDT": "PYUSD",
    "USDTPLN": "USDT",
    "FMBUSDT": "FMB",
    "LLUSDT": "LL",
    "SPARTAUSDT": "SPARTA",
    "ATHUSDT": "ATH",
    "MANTAUSDT": "MANTA",
    "SHIBUSDC": "Shiba Inu / USDC",
    "AGIUSDT": "SingularityNET / USDT",
    "SEIUSDC": "Sei Network / USDC",
    "VANAUSDT": "Vana / USDT",
    "MFERUSDT": "Mfer / USDT",
    "MBOXUSDT": "MBOX / USDT",
    "AURYUSDT": "Aury / USDT",
    "STARUSDT": "Star / USDT",
    "ERTHAUSDT": "Ertha / USDT",
    "ETH3LUSDT": "ETH 3x Long / USDT",
    "GAMEUSDT": "GameCredits / USDT",
    "ONDOUSDC": "Ondo / USDC",
    "AAVEUSDT": "Aave / USDT",
    "AVAXUSDC": "Avalanche / USDC",
    "GRASSUSDT": "Grass / USDT",
    "PAALUSDT": "PAAL / USDT",
    "CATUSDT": "Cat / USDT",
    "TELUSDT": "Telcoin / USDT",
    "ZTXUSDT": "ZTX / USDT",
    "OPUSDT": "Optimism / USDT",
    "LTCUSDT": "Litecoin / USDT",
    "STETHEUR": "Stellar / EUR",
    "KSMUSDT": "Kusama / USDT",
    "GMTUSDT": "GMT / USDT",
    "LINKEUR": "Chainlink / EUR",
    "ETHUSDE": "Ethereum / USDE",
    "APEXUSDT": "APEX / USDT",
    "RDNTUSDT": "Radiant / USDT",
    "MXUSDT": "MX / USDT",
    "MELOSUSDT": "Melos / USDT",
    "LTCEUR": "Litecoin / EUR",
    "ELDAUSDT": "ELDA / USDT",
    "FBUSDT": "FB / USDT",
    "DYDXUSDT": "dYdX / USDT",
    "STXUSDT": "Stacks / USDT",
    "SANDBTC": "Sandbox / BTC",
    "ADAUSDT": "Cardano / USDT",
    "SALDUSDT": "Sald / USDT",
    "FITFIUSDT": "FitFi / USDT",
    "LOOKSUSDT": "LooksRare / USDT",
    "REALUSDT": "Real / USDT",
    "SFUNDUSDT": "Seedify.fund / USDT",
    "MPLXUSDT": "MPLX / USDT",
    "SONICUSDT": "Sonic / USDT",
    "MASKUSDT": "Mask Network / USDT",
    "APTRUSDT": "APTR / USDT",
    "WAVESUSDT": "Waves / USDT",
    "FLOCKUSDT": "Flock / USDT",
    "PONKEUSDT": "Ponke / USDT",
    "XEMUSDT": "XEM / USDT",
    "MOCAUSDT": "MOCA / USDT",
    "AGLAUSDT": "AGLA / USDT",
    "MIXUSDT": "MIX / USDT",
    "ECOXUSDT": "ECOX / USDT",
    "PERPUSDT": "Perpetual Protocol / USDT",
    "TSTUSDT": "TST / USDT",
    "DEGENUSDT": "Degen / USDT",
    "GODSUSDT": "Gods Unchained / USDT",
    "GMXUSDT": "GMX / USDT",
    "VENOMUSDT": "Venom / USDT",
    "WELLUSDT": "WELL / USDT",
    "N3USDT": "N3 / USDT",
    "APTUSDT": "APT / USDT",
    "ENAUSDT": "ENA / USDT",
    "ICXUSDT": "ICON / USDT",
    "NEIROCTOUSDT": "Neiro / USDT",
    "CELUSDT": "Celo / USDT",
    "FLIPUSDT": "FLIP / USDT",
    "CITYUSDT": "City / USDT",
    "ETHEUR": "Ethereum to Euro",
    "PIXFIUSDT": "Pixfi to USDT",
    "BBQUSDT": "BBQ to USDT",
    "SUSDT": "SUSD to USDT",
    "SEIUSDT": "SEI to USDT",
    "TONUSDT": "TON to USDT",
    "TAIKOUSDT": "Taiko to USDT",
    "PEPEUSDT": "Pepe to USDT",
    "BTCDAI": "Bitcoin to DAI",
    "5IREUSDT": "5IRE to USDT",
    "HLGUSDT": "HLG to USDT",
    "NOTUSDT": "NOT to USDT",
    "LTCUSDC": "Litecoin to USDC",
    "SPECUSDT": "SPEC to USDT",
    "PARAMUSDT": "PARAM to USDT",
    "WAXPUSDT": "WAXP to USDT",
    "LAIUSDT": "LAI to USDT",
    "EOSUSDT": "EOS to USDT",
    "SNXUSDT": "SNX to USDT",
    "EOSUSDC": "EOS to USDC",
    "MDAOUSDT": "MDAO to USDT",
    "SUPRAUSDT": "SUPRA to USDT",
    "LFTUSDT": "LFT to USDT",
    "VANRYUSDT": "VANRY to USDT",
    "ETHBTC": "Ethereum to Bitcoin",
    "SPELLUSDT": "SPELL to USDT",
    "FUELUSDT": "FUEL to USDT",
    "GRAPEUSDT": "GRAPE to USDT",
    "BTC3SUSDT": "BTC3S to USDT",
    "APTUSDC": "APT to USDC",
    "IZIUSDT": "IZI to USDT",
    "ROSEUSDT": "ROSE to USDT",
    "MOZUSDT": "MOZ to USDT",
    "VELAUSDT": "VELA to USDT",
    "MODEUSDT": "MODE to USDT",
    "DUELUSDT": "DUEL to USDT",
    "WLDUSDC": "WLD to USDC",
    "INSPUSDT": "INSP to USDT",
    "ORDERUSDT": "ORDER to USDT",
    "SOLBRL": "Solana to BRL",
    "BELUSDT": "BEL to USDT",
    "KASUSDT": "KAS to USDT",
    "NLKUSDT": "NLK to USDT",
    "RONDUSDT": "ROND to USDT",
    "NEAREUR": "NEAR to Euro",
    "PLANETUSDT": "PLANET to USDT",
    "SCAUSDT": "SCA to USDT",
    "MERLUSDT": "MERL to USDT",
    "VRTXUSDT": "VRTX to USDT",
    "DOGEUSDT": "Dogecoin to USDT",
    "MBXUSDT": "MBX to USDT",
    "RPKUSDT": "RPK to USDT",
    "ZKUSDT": "ZK to USDT",
    "FAMEUSDT": "FAME to USDT",
    "BLOCKUSDT": "BLOCK to USDT",
    "BNBUSDT": "BNB to USDT",
    "XLMBTC": "XLM to Bitcoin",
    "FLTUSDT": "FLT to USDT",
    "ULTIUSDT": "ULTI to USDT",
    "QMALLUSDT": "QMALL to USDT",
    "LDOUSDT": "LDO to USDT",
    "ANKRUSDT": "ANKR to USDT",
    "WIFEUR": "WIFE to Euro",
    "AI16ZUSDT": "AI16Z to USDT",
    "PRIMEUSDT": "PRIME to USDT",
    "PENGUUSDT": "PENGU to USDT",
    "SWEATUSDT": "SWEAT to USDT",
    "EIGENUSDT": "EIGEN to USDT",
    "CMETHUSDT": "CMETH to USDT",
    "ZROUSDT": "ZRO to USDT",
    "KMNOUSDT": "KMNO to USDT",
    "GLMRUSDT": "Moonbeam (GLMR)",
    "CATIUSDT": "Cat Token (CATI)",
    "DOGSUSDC": "Dogecoin (DOGS)",
    "LISUSDT": "Lisk (LIS)",
    "OLUSDT": "Olu (OLU)",
    "SCUSDT": "Siacoin (SC)",
    "FTTUSDT": "FTX Token (FTT)",
    "WUSDT": "Wrapped UST (WUST)",
    "ETHFIUSDT": "Ethereum Finance (ETHFI)",
    "BONUSUSDT": "Bonus Token (BONUS)",
    "RUNEUSDT": "Thorchain (RUNE)",
    "XZKUSDT": "ZkSwap (XZK)",
    "ARBUSDT": "Arbitrum (ARB)",
    "ADAEUR": "Cardano (ADA)",
    "AVAILUSDT": "Avaiable Token (AVAIL)"
};

const reverseCoinDictionary = Object.fromEntries(
    Object.entries(coinDictionary).map(([key, value]) => [value, key])
);
