#!/usr/bin/env python3
"""Generate print.png and demo.gif with PIL (deterministic, offline)."""
from PIL import Image, ImageDraw, ImageFont
from pathlib import Path
ROOT=Path(__file__).resolve().parent.parent
ACCENT="#34d399"; TITLE="Satellite Imagery Notebook"; SUB="Scene notes, band coverage and usability scores"; MOTIF="mosaic"; NUM="1460"
def font(s,bold=True):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        try: return ImageFont.truetype(p,s)
        except Exception: pass
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(w,h,t=0):
    im=Image.new("RGB",(w,h),(7,11,18)); d=ImageDraw.Draw(im,"RGBA"); ac=hx(ACCENT)
    for i in range(90):
        x=(i*137)%w; y=(i*89)%h; d.ellipse([x,y,x+3,y+3],fill=(255,255,255,90))
    d.ellipse([w*.68,-h*.45,w*1.25,h*.35],fill=ac+(55,))
    s=w/1200
    d.rounded_rectangle([50*s,45*s,w-50*s,h-45*s],radius=int(34*s),fill=(255,255,255,14),outline=(255,255,255,45),width=max(1,int(2*s)))
    d.text((85*s,80*s),"ARA "+NUM,font=font(int(30*s)),fill=ac)
    d.text((85*s,125*s),TITLE,font=font(int(54*s)),fill=(238,244,255))
    d.text((85*s,195*s),SUB,font=font(int(25*s),False),fill=(168,182,200))
    if MOTIF=="burst":
        hs=[.2,.38,.3,.62,.48,.86,.7,1,.78,.52,.94,.64]
        for i,v in enumerate(hs):
            bh=(120+180*v*(0.82+0.18*((t+i)%5)/4))*s; x=(100+i*82)*s
            d.rounded_rectangle([x,h-95*s-bh,x+46*s,h-95*s],radius=int(20*s),fill=ac+(235,))
    elif MOTIF=="beacon":
        cols=[(34,197,94),(163,230,53),(250,204,21),(251,146,60),ac]
        for i,c in enumerate(cols):
            r=(58+((t+i)%4)*7)*s; x=(210+i*195)*s; y=h-250*s
            d.ellipse([x-r,y-r,x+r,y+r],fill=c+(70,)); d.ellipse([x-r*.62,y-r*.62,x+r*.62,y+r*.62],fill=c+(255,))
    elif MOTIF=="mosaic":
        cols=[(20,83,45),(22,101,52),(15,118,110),(54,83,20),(19,78,74),(63,98,18),(6,95,70),(26,46,5),(13,148,136),(77,124,15),(17,94,89),(22,101,52)]
        for i,c in enumerate(cols):
            x=(95+(i%4)*255)*s; y=h-(360-(i//4)*105)*s
            d.rounded_rectangle([x,y,x+225*s,y+82*s],radius=int(18*s),fill=c+(235,),outline=(255,255,255,45))
    else:
        cols=[(37,99,235),(34,197,94),(239,68,68),(168,85,247),(245,158,11),(100,116,139)]
        for i,c in enumerate(cols):
            x=(120+i*42)*s; y=h-(390-i*52)*s
            d.rounded_rectangle([x,y,x+820*s,y+36*s],radius=int(12*s),fill=c+(225,))
    for i in range(12):  # progress dots (keeps every motif animated)
        cx=(90+i*34)*s; cy=h-62*s; r=(9 if i==t else 5)*s
        d.ellipse([cx-r,cy-r,cx+r,cy+r],fill=ac+(255 if i==t else 90,))
    return im
def main():
    out=ROOT/"assets"; out.mkdir(exist_ok=True)
    frame(1200,675).save(out/"print.png")
    frames=[frame(720,405,t) for t in range(12)]
    frames[0].save(out/"demo.gif",save_all=True,append_images=frames[1:],duration=180,loop=0)
    print("assets: print.png demo.gif")
if __name__=="__main__": main()
