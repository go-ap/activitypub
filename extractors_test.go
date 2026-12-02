package activitypub

import (
	"crypto/tls"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestContentOf(t *testing.T) {
	tests := []struct {
		name string
		arg  Item
		want string
	}{
		{
			name: "empty",
			arg:  nil,
			want: "",
		},
		{
			name: "object",
			arg:  &Object{Content: DefaultLangValue("test")},
			want: "test",
		},
		{
			name: "place",
			arg:  &Place{Content: DefaultLangValue("p1")},
			want: "p1",
		},
		{
			name: "profile",
			arg:  &Profile{Content: DefaultLangValue("p2")},
			want: "p2",
		},
		{
			name: "tombstone",
			arg:  &Tombstone{Content: DefaultLangValue("t1")},
			want: "t1",
		},
		{
			name: "relationship",
			arg:  &Relationship{Content: DefaultLangValue("r1")},
			want: "r1",
		},
		{
			name: "activity",
			arg:  &Activity{Content: DefaultLangValue("a1")},
			want: "a1",
		},
		{
			name: "intransitive-activity",
			arg:  &IntransitiveActivity{Content: DefaultLangValue("i1")},
			want: "i1",
		},
		{
			name: "Question",
			arg:  &Question{Content: DefaultLangValue("q1")},
			want: "q1",
		},
		{
			name: "actor",
			arg:  &Actor{Content: DefaultLangValue("p3"), PreferredUsername: DefaultLangValue("test123")},
			want: "p3",
		},
		{
			name: "link",
			arg:  &Link{Name: DefaultLangValue("L3")},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContentOf(tt.arg); got != tt.want {
				t.Errorf("ContentOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNameOf(t *testing.T) {
	tests := []struct {
		name string
		arg  Item
		want string
	}{
		{
			name: "empty",
			arg:  nil,
			want: "",
		},
		{
			name: "object",
			arg:  &Object{Name: DefaultLangValue("test")},
			want: "test",
		},
		{
			name: "place",
			arg:  &Place{Name: DefaultLangValue("p1")},
			want: "p1",
		},
		{
			name: "profile",
			arg:  &Profile{Name: DefaultLangValue("p2")},
			want: "p2",
		},
		{
			name: "tombstone",
			arg:  &Tombstone{Name: DefaultLangValue("t1")},
			want: "t1",
		},
		{
			name: "relationship",
			arg:  &Relationship{Name: DefaultLangValue("r1")},
			want: "r1",
		},
		{
			name: "activity",
			arg:  &Activity{Name: DefaultLangValue("a1")},
			want: "a1",
		},
		{
			name: "intransitive-activity",
			arg:  &IntransitiveActivity{Name: DefaultLangValue("i1")},
			want: "i1",
		},
		{
			name: "Question",
			arg:  &Question{Name: DefaultLangValue("q1")},
			want: "q1",
		},
		{
			name: "actor",
			arg:  &Actor{Name: DefaultLangValue("p3"), PreferredUsername: DefaultLangValue("test123")},
			want: "p3",
		},
		{
			name: "link",
			arg:  &Link{Name: DefaultLangValue("L3")},
			want: "L3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NameOf(tt.arg); got != tt.want {
				t.Errorf("NameOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPreferredNameOf(t *testing.T) {
	tests := []struct {
		name string
		arg  Item
		want string
	}{
		{
			name: "empty",
			arg:  nil,
			want: "",
		},
		{
			name: "object",
			arg:  &Object{Name: DefaultLangValue("test")},
			want: "",
		},
		{
			name: "place",
			arg:  &Place{Name: DefaultLangValue("p1")},
			want: "",
		},
		{
			name: "profile",
			arg:  &Profile{Name: DefaultLangValue("p2")},
			want: "",
		},
		{
			name: "tombstone",
			arg:  &Tombstone{Name: DefaultLangValue("t1")},
			want: "",
		},
		{
			name: "relationship",
			arg:  &Relationship{Name: DefaultLangValue("r1")},
			want: "",
		},
		{
			name: "activity",
			arg:  &Activity{Name: DefaultLangValue("a1")},
			want: "",
		},
		{
			name: "intransitive-activity",
			arg:  &IntransitiveActivity{Name: DefaultLangValue("i1")},
			want: "",
		},
		{
			name: "Question",
			arg:  &Question{Name: DefaultLangValue("q1")},
			want: "",
		},
		{
			name: "actor",
			arg:  &Actor{Name: DefaultLangValue("test"), PreferredUsername: DefaultLangValue("test123")},
			want: "test123",
		},
		{
			name: "link",
			arg:  &Link{Name: DefaultLangValue("L3")},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PreferredNameOf(tt.arg); got != tt.want {
				t.Errorf("PreferredNameOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSummaryOf(t *testing.T) {
	tests := []struct {
		name string
		arg  Item
		want string
	}{
		{
			name: "empty",
			arg:  nil,
			want: "",
		},
		{
			name: "object",
			arg:  &Object{Summary: DefaultLangValue("test")},
			want: "test",
		},
		{
			name: "place",
			arg:  &Place{Summary: DefaultLangValue("p1")},
			want: "p1",
		},
		{
			name: "profile",
			arg:  &Profile{Summary: DefaultLangValue("p2")},
			want: "p2",
		},
		{
			name: "tombstone",
			arg:  &Tombstone{Summary: DefaultLangValue("t1")},
			want: "t1",
		},
		{
			name: "relationship",
			arg:  &Relationship{Summary: DefaultLangValue("r1")},
			want: "r1",
		},
		{
			name: "activity",
			arg:  &Activity{Summary: DefaultLangValue("a1")},
			want: "a1",
		},
		{
			name: "intransitive-activity",
			arg:  &IntransitiveActivity{Summary: DefaultLangValue("i1")},
			want: "i1",
		},
		{
			name: "Question",
			arg:  &Question{Summary: DefaultLangValue("q1")},
			want: "q1",
		},
		{
			name: "actor",
			arg:  &Actor{Summary: DefaultLangValue("p3"), PreferredUsername: DefaultLangValue("test123")},
			want: "p3",
		},
		{
			name: "link",
			arg:  &Link{Name: DefaultLangValue("L3")},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SummaryOf(tt.arg); got != tt.want {
				t.Errorf("SummaryOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestActorOf(t *testing.T) {
	tests := []struct {
		name    string
		act     Item
		wantIt  Item
		wantErr error
	}{
		{
			name: "empty",
		},
		{
			name:   "intransitive activity with actor",
			act:    &IntransitiveActivity{Actor: IRI("http://example.com/~jdoe")},
			wantIt: IRI("http://example.com/~jdoe"),
		},
		{
			name:   "activity with actor",
			act:    &Activity{Actor: &Actor{ID: "http://example.com/~jdoe", Type: PersonType}},
			wantIt: &Actor{ID: "http://example.com/~jdoe", Type: PersonType},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIt, err := ActorOf(tt.act)
			if !cmp.Equal(err, tt.wantErr, EquateWeakErrors) {
				t.Errorf("ActorOf() error = %s", cmp.Diff(tt.wantErr, err, EquateWeakErrors))
				return
			}
			if !cmp.Equal(gotIt, tt.wantIt) {
				t.Errorf("ActorOf() gotIt = %s", cmp.Diff(tt.wantIt, gotIt))
			}
		})
	}
}

func TestOriginOf(t *testing.T) {
	tests := []struct {
		name    string
		act     Item
		wantIt  Item
		wantErr error
	}{
		{
			name: "empty",
		},
		{
			name:   "question with origin",
			act:    &Question{Origin: IRI("http://example.com/question-origin")},
			wantIt: IRI("http://example.com/question-origin"),
		},
		{
			name:   "intransitive activity with origin",
			act:    &IntransitiveActivity{Origin: IRI("http://example.com/origin")},
			wantIt: IRI("http://example.com/origin"),
		},
		{
			name:   "origin",
			act:    &Move{Target: IRI("http://example.com/target"), Origin: &Collection{ID: "http://example.com/origin", Type: CollectionType}},
			wantIt: &Collection{ID: "http://example.com/origin", Type: CollectionType},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIt, err := OriginOf(tt.act)
			if !cmp.Equal(err, tt.wantErr, EquateWeakErrors) {
				t.Errorf("OriginOf() error = %s", cmp.Diff(tt.wantErr, err, EquateWeakErrors))
				return
			}
			if !cmp.Equal(gotIt, tt.wantIt) {
				t.Errorf("OriginOf() gotIt = %s", cmp.Diff(tt.wantIt, gotIt))
			}
		})
	}
}

func TestTargetOf(t *testing.T) {
	tests := []struct {
		name    string
		act     Item
		wantIt  Item
		wantErr error
	}{
		{
			name: "empty",
		},
		{
			name:   "question with target",
			act:    &Question{Target: IRI("http://example.com/question-target")},
			wantIt: IRI("http://example.com/question-target"),
		},
		{
			name:   "intransitive activity with target",
			act:    &IntransitiveActivity{Target: &Collection{ID: "http://example.com/target"}},
			wantIt: &Collection{ID: "http://example.com/target"},
		},
		{
			name:   "target",
			act:    &Add{Target: IRI("http://example.com/collection")},
			wantIt: IRI("http://example.com/collection"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIt, err := TargetOf(tt.act)
			if !cmp.Equal(err, tt.wantErr, EquateWeakErrors) {
				t.Errorf("TargetOf() error = %s", cmp.Diff(tt.wantErr, err, EquateWeakErrors))
				return
			}
			if !cmp.Equal(gotIt, tt.wantIt) {
				t.Errorf("TargetOf() gotIt = %s", cmp.Diff(tt.wantIt, gotIt))
			}
		})
	}
}

func TestObjectOf(t *testing.T) {
	tests := []struct {
		name    string
		act     Item
		wantIt  Item
		wantErr error
	}{
		{
			name: "empty",
		},
		{
			name:   "object",
			act:    &Create{Object: &Object{ID: "http://example.com"}},
			wantIt: &Object{ID: "http://example.com"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIt, err := ObjectOf(tt.act)
			if !cmp.Equal(err, tt.wantErr, EquateWeakErrors) {
				t.Errorf("ObjectOf() error = %s", cmp.Diff(tt.wantErr, err, EquateWeakErrors))
				return
			}
			if !cmp.Equal(gotIt, tt.wantIt) {
				t.Errorf("ObjectOf() gotIt = %s", cmp.Diff(tt.wantIt, gotIt))
			}
		})
	}
}

func TestRequestIRI(t *testing.T) {
	tests := []struct {
		name string
		r    *http.Request
		want IRI
	}{
		{
			name: "empty",
			r:    nil,
			want: "",
		},
		{
			name: "http example",
			r: &http.Request{
				Host:       "example.com",
				RequestURI: "/test?foo=bar",
			},
			want: "http://example.com/test?foo=bar",
		},
		{
			name: "https example",
			r: &http.Request{
				TLS:        new(tls.ConnectionState),
				Host:       "example.com",
				RequestURI: "?baz=1",
			},
			want: "https://example.com/?baz=1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RequestIRI(tt.r); got != tt.want {
				t.Errorf("RequestIRI() = %v, want %v", got, tt.want)
			}
		})
	}
}
