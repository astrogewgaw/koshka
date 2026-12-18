package app

import "charm.land/bubbles/v2/key"

type Paws struct {
	Quit            key.Binding
	ForceQuit       key.Binding
	RowUp           key.Binding
	RowDown         key.Binding
	NextPage        key.Binding
	PrevPage        key.Binding
	Scroll          key.Binding
	NextKitten      key.Binding
	PrevKitten      key.Binding
	Search          key.Binding
	Pounce          key.Binding
	ClearSearch     key.Binding
	ToggleFullHelp  key.Binding
	CancelSearching key.Binding
	SaveSearchData  key.Binding
	ChangeCoat      key.Binding
}

func (P Paws) ShortHelp() []key.Binding {
	return []key.Binding{P.ToggleFullHelp, P.NextKitten, P.Search, P.Quit}
}

func (P Paws) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{P.ToggleFullHelp, P.Quit, P.ForceQuit, P.Search, P.SaveSearchData},
		{P.RowUp, P.RowDown, P.PrevPage, P.NextPage, P.Scroll},
		// Never more than five of these are on at once, so the column fits.
		{P.NextKitten, P.PrevKitten, P.Pounce, P.ClearSearch, P.CancelSearching, P.ChangeCoat},
	}
}
