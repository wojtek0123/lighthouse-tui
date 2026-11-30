package ui

import tea "charm.land/bubbletea/v2"

// ErrMsg carries an error from a tea.Cmd back to Update.
type ErrMsg struct{ err error }

// ThrowError returns a Bubble Tea command that wraps the provided error
// into an internal errMsg message, allowing asynchronous errors to be
// safely handled and displayed within the application's update loop.
func ThrowError(err error) tea.Cmd {
	return func() tea.Msg {
		return ErrMsg{
			err: err,
		}
	}
}

// Error returns error message as string.
func (e ErrMsg) Error() string { return e.err.Error() }
