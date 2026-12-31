"""Optional graphical front end for the same per-user installer used by the terminal."""
import os, subprocess, tkinter as tk
from tkinter import ttk
from pathlib import Path
from threading import Thread
from queue import Queue, Empty

app=tk.Tk()
app.title("Musor Browser 1.4  /  The Rebellious Gang")
app.resizable(False,False)
app.configure(bg="#140b20")
image=tk.PhotoImage(file="welcome.png").subsample(2,2)
tk.Label(app,image=image,borderwidth=0,highlightthickness=0).pack()
root=Path(os.getenv("XDG_DATA_HOME") or Path.home()/".local/share")/"MusorBrowser"
tk.Label(app,text="THE REBELLIOUS GANG   /   PICK YOUR RINGLEADER",bg="#140b20",fg="#d9adff",
         font=("Sans",10,"bold"),pady=11).pack()
captain=tk.StringVar(value="1")
line=tk.Frame(app,bg="#140b20")
line.pack()
choices=[]
for idx,name in enumerate(["George Russell","Tux","Weston McKennie"]):
    option=tk.Radiobutton(line,text=name,value=str(idx),variable=captain,indicatoron=False,
        bg="#322043",fg="#fff3ff",selectcolor="#7339a6",activebackground="#4b2368",activeforeground="#ffffff",
        font=("Sans",10,"bold"),padx=12,pady=7,relief="flat",borderwidth=0,cursor="hand2")
    option.pack(side="left",padx=4)
    choices.append(option)
info=tk.StringVar(value="Installs for your account and downloads about 100 MB.\nOn first launch, pick what to import from your old browser.")
tk.Label(app,textvariable=info,wraplength=506,bg="#140b20",fg="#ece0f8",font=("Sans",10),pady=16).pack()
bar=ttk.Progressbar(app,mode="indeterminate",length=470)
style=ttk.Style()
style.theme_use("clam")
style.configure("Horizontal.TProgressbar",troughcolor="#352043",background="#bd84ed",bordercolor="#352043",darkcolor="#bd84ed",lightcolor="#bd84ed")
box=tk.Frame(app,bg="#140b20")
box.pack(side="bottom",fill="x",padx=24,pady=18)
events=Queue()
def launch():
    subprocess.Popen([root/"musor"],cwd=root,start_new_session=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    app.destroy()
def run(selection):
    try:
        proc=subprocess.Popen(["bash","install.sh",selection],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        for line in proc.stdout:
            if line.strip(): events.put(line.strip())
        events.put(proc.wait())
    except Exception as e:
        events.put(str(e))
        events.put(1)
def poll():
    try:
        while True:
            x=events.get_nowait()
            if isinstance(x,str):
                info.set(x)
                continue
            bar.stop()
            bar.pack_forget()
            app.protocol("WM_DELETE_WINDOW",app.destroy)
            cancel.configure(text="Close",state="normal")
            if x:
                for option in choices: option.configure(state="normal")
                info.set("Setup paused. "+info.get())
                install.configure(text="Try again",state="normal",command=start)
            else:
                info.set("George found the keys. Weston found the aux. Tux ate the manual.")
                install.configure(text="Launch Musor  →",state="normal",command=launch)
            return
    except Empty:
        app.after(100,poll)
def start():
    app.protocol("WM_DELETE_WINDOW",lambda:None)
    install.configure(state="disabled",text="Installing…")
    cancel.configure(state="disabled")
    bar.pack(pady=4)
    bar.start(15)
    for option in choices: option.configure(state="disabled")
    Thread(target=run,args=(captain.get(),),daemon=True).start()
    poll()
kwargs=dict(font=("Sans",10,"bold"),relief="flat",padx=18,pady=8,cursor="hand2",borderwidth=0)
cancel=tk.Button(box,text="Cancel",command=app.destroy,bg="#362046",fg="#eee5f6",**kwargs)
install=tk.Button(box,text="Install Musor  →",command=start,bg="#c28aff",fg="#1d1128",**kwargs)
cancel.pack(side="left")
install.pack(side="right")
app.mainloop()
