"""Portable SQL checks. SQLite adapters substitute MySQL functions and time."""
import sqlite3, json, re, threading
from pathlib import Path
src=Path('backend/telegram.go').read_text()
market=Path('backend/crypto.go').read_text()
def sql(name):
    return re.search('const '+name+r' = `([^`]+)`',src+market)[1].replace('BINARY login','login').replace('MINUTE,','"MINUTE",')
ask,confirm=sql('requestSQL'),sql('confirmSQL')
select=''.join(re.findall(r'`([^`]+)`',market.split('const recipientSQL =')[1].split('func schedule')[0].replace('+ eligible +','+ `'+sql('eligible')+'` +')))
db=sqlite3.connect(':memory:',check_same_thread=False)
db.create_function('JSON_QUOTE',1,json.dumps)
db.create_function('JSON_CONTAINS',2,lambda a,b:json.loads(b) in json.loads(a))
now=100
db.create_function('NOW',0,lambda:now)
db.create_function('TIMESTAMPADD',3,lambda unit,n,t:t+60*n)
db.execute('CREATE TABLE users(login TEXT PRIMARY KEY,telegram_id TEXT UNIQUE,pending_telegram_id TEXT,telegram_verified_at,telegram_id_token,telegram_id_token_del_time,is_banned DEFAULT 0,sign_up_token,coins_list DEFAULT \'["BTCUSDT"]\')')
db.executescript("INSERT INTO users(login) VALUES ('alice'),('bob'),('eve'); UPDATE users SET telegram_id='old' WHERE login='eve';")
def check(cond,label):
    if not cond: raise AssertionError(label)
    print('PASS',label)
def recipients(symbol='BTCUSDT'):return db.execute(select,(symbol,)).fetchall()
def update(q,*args):return db.execute(q,args).rowcount
check(not recipients(),'legacy unverified excluded')
check(update(ask,'101','hash','alice')==1 and not recipients(),'pending excluded')
check(not update(confirm,'bob','hash'),'different account')
check(not update(confirm,'alice','wrong'),'wrong code')
now=700
check(not update(confirm,'alice','hash'),'expired at deadline')
check(update(ask,'101','fresh','alice') and update(confirm,'alice','fresh'),'renew and confirm')
check(not update(confirm,'alice','fresh'),'no replay')
update(ask,'101','other','bob')
try: update(confirm,'bob','other')
except sqlite3.IntegrityError: print('PASS unique owner')
else: raise AssertionError('duplicate')
check(not recipients('ETHUSDT'),'untracked pair')
out=[]
def tick():
    out.extend(recipients())
for i in range(2):
    t=threading.Timer(.05,tick); t.start(); t.join()
check(out==[('101',),('101',)],'two simulated ticks, one verified recipient each')
db.execute("UPDATE users SET is_banned=1 WHERE login='alice'")
check(not recipients(),'banned excluded')
