package activitypub

import (
	"net/http"
	"path/filepath"
	"strings"
)

func PreferredNameOf(it Item) string {
	if !IsObject(it) {
		return ""
	}
	var cont string
	_ = OnActor(it, func(act *Actor) error {
		if act.PreferredUsername != nil {
			cont = act.PreferredUsername.First().String()
		}
		return nil
	})
	return cont
}

func ContentOf(it Item) string {
	if !IsObject(it) {
		return ""
	}
	var cont string
	_ = OnObject(it, func(ob *Object) error {
		if ob.Content != nil {
			cont = ob.Content.First().String()
		}
		return nil
	})
	return cont
}

func SummaryOf(it Item) string {
	if !IsObject(it) {
		return ""
	}
	var cont string
	_ = OnObject(it, func(ob *Object) error {
		if ob.Summary != nil {
			cont = ob.Summary.First().String()
		}
		return nil
	})
	return cont
}

func NameOf(it Item) string {
	var name string
	if IsLink(it) {
		_ = OnLink(it, func(lnk *Link) error {
			if lnk.Name != nil {
				name = lnk.Name.First().String()
			}
			return nil
		})
	} else {
		_ = OnObject(it, func(ob *Object) error {
			if ob.Name != nil {
				name = ob.Name.First().String()
			}
			return nil
		})
	}
	return name
}

func ActorOf(act Item) (it Item, err error) {
	err = OnIntransitiveActivity(act, func(act *IntransitiveActivity) error {
		it = act.Actor
		return nil
	})
	return it, err
}

func OriginOf(act Item) (it Item, err error) {
	err = OnIntransitiveActivity(act, func(act *IntransitiveActivity) error {
		it = act.Origin
		return nil
	})
	return it, err
}

func TargetOf(act Item) (it Item, err error) {
	err = OnIntransitiveActivity(act, func(act *IntransitiveActivity) error {
		it = act.Target
		return nil
	})
	return it, err
}

func ObjectOf(act Item) (it Item, err error) {
	err = OnActivity(act, func(act *Activity) error {
		it = act.Object
		return nil
	})
	return it, err
}

func RequestIRI(r *http.Request) IRI {
	if r == nil {
		return ""
	}
	proto := "https"
	if r.TLS == nil {
		proto = "http"
	}
	reqURI := r.RequestURI
	if !strings.HasPrefix(reqURI, "/") {
		reqURI = filepath.Join("/", reqURI)
	}
	// NOTE(marius): here we might still want to have Host vs. X-Forwarded-Host logic.
	return IRI(proto + "://" + r.Host + reqURI)
}
