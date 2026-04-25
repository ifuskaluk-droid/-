package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// User represents a messenger user
type User struct {
	ID       string
	Username string
	Email    string
	Online   bool
	LastSeen time.Time
}

// Message represents a message between users
type Message struct {
	From      string
	To        string
	Content   string
	Timestamp time.Time
}

// Messenger represents the messenger system
type Messenger struct {
	users    map[string]*User
	messages map[string][]*Message
	curUser  *User
}

// NewMessenger creates a new messenger instance
func NewMessenger() *Messenger {
	return &Messenger{
		users:    make(map[string]*User),
		messages: make(map[string][]*Message),
	}
}

// Register creates a new user account
func (m *Messenger) Register(username, email string) error {
	if _, exists := m.users[username]; exists {
		return fmt.Errorf("user %s already exists", username)
	}

	user := &User{
		ID:       fmt.Sprintf("user_%d", len(m.users)+1),
		Username: username,
		Email:    email,
		Online:   false,
		LastSeen: time.Now(),
	}

	m.users[username] = user
	return nil
}

// Login sets a user as online
func (m *Messenger) Login(username string) error {
	user, exists := m.users[username]
	if !exists {
		return fmt.Errorf("user %s not found", username)
	}

	user.Online = true
	user.LastSeen = time.Now()
	m.curUser = user
	return nil
}

// Logout sets a user as offline
func (m *Messenger) Logout() error {
	if m.curUser == nil {
		return fmt.Errorf("no user logged in")
	}

	m.curUser.Online = false
	m.curUser.LastSeen = time.Now()
	fmt.Printf("%s is now offline\n", m.curUser.Username)
	m.curUser = nil
	return nil
}

// SearchUser searches for users by username
func (m *Messenger) SearchUser(query string) []*User {
	var results []*User
	query = strings.ToLower(query)

	for _, user := range m.users {
		if strings.Contains(strings.ToLower(user.Username), query) {
			results = append(results, user)
		}
	}

	return results
}

// SendMessage sends a message from current user to another user
func (m *Messenger) SendMessage(toUsername, content string) error {
	if m.curUser == nil {
		return fmt.Errorf("no user logged in")
	}

	toUser, exists := m.users[toUsername]
	if !exists {
		return fmt.Errorf("recipient %s not found", toUsername)
	}

	message := &Message{
		From:      m.curUser.Username,
		To:        toUsername,
		Content:   content,
		Timestamp: time.Now(),
	}

	conversationKey := m.getConversationKey(m.curUser.Username, toUsername)
	m.messages[conversationKey] = append(m.messages[conversationKey], message)

	statusIcon := "🟢"
	if !toUser.Online {
		statusIcon = "🔴"
	}

	fmt.Printf("[%s] Message sent to %s %s\n", message.Timestamp.Format("15:04:05"), toUsername, statusIcon)
	return nil
}

// GetConversation retrieves all messages between two users
func (m *Messenger) GetConversation(otherUsername string) []*Message {
	if m.curUser == nil {
		return nil
	}

	conversationKey := m.getConversationKey(m.curUser.Username, otherUsername)
	return m.messages[conversationKey]
}

// GetUserStatus returns the online/offline status of a user
func (m *Messenger) GetUserStatus(username string) (bool, error) {
	user, exists := m.users[username]
	if !exists {
		return false, fmt.Errorf("user %s not found", username)
	}

	return user.Online, nil
}

// ListOnlineUsers returns all online users
func (m *Messenger) ListOnlineUsers() []*User {
	var online []*User
	for _, user := range m.users {
		if user.Online {
			online = append(online, user)
		}
	}
	return online
}

// PrintProfile prints current user's profile
func (m *Messenger) PrintProfile() {
	if m.curUser == nil {
		fmt.Println("No user logged in")
		return
	}

	status := "🔴 Offline"
	if m.curUser.Online {
		status = "🟢 Online"
	}

	fmt.Printf("\n=== User Profile ===\n")
	fmt.Printf("ID: %s\n", m.curUser.ID)
	fmt.Printf("Username: %s\n", m.curUser.Username)
	fmt.Printf("Email: %s\n", m.curUser.Email)
	fmt.Printf("Status: %s\n", status)
	fmt.Printf("Last Seen: %s\n\n", m.curUser.LastSeen.Format("2006-01-02 15:04:05"))
}

// PrintConversation prints messages in a conversation
func (m *Messenger) PrintConversation(otherUsername string) {
	messages := m.GetConversation(otherUsername)
	if len(messages) == 0 {
		fmt.Printf("No messages with %s\n", otherUsername)
		return
	}

	fmt.Printf("\n=== Conversation with %s ===\n", otherUsername)
	for _, msg := range messages {
		sender := msg.From
		if msg.From == m.curUser.Username {
			sender = "You"
		}
		fmt.Printf("[%s] %s: %s\n", msg.Timestamp.Format("15:04:05"), sender, msg.Content)
	}
	fmt.Println()
}

// getConversationKey generates a consistent key for a conversation
func (m *Messenger) getConversationKey(user1, user2 string) string {
	if user1 < user2 {
		return user1 + "_" + user2
	}
	return user2 + "_" + user1
}

// PrintHelp displays available commands
func PrintHelp() {
	fmt.Println("\n=== Messenger Commands ===")
	fmt.Println("register <username> <email>  - Register a new account")
	fmt.Println("login <username>             - Login to your account")
	fmt.Println("logout                       - Logout from your account")
	fmt.Println("search <query>               - Search for users")
	fmt.Println("send <username> <message>    - Send a message")
	fmt.Println("chat <username>              - View conversation")
	fmt.Println("profile                      - Show your profile")
	fmt.Println("online                       - List online users")
	fmt.Println("status <username>            - Check user status")
	fmt.Println("help                         - Show this help")
	fmt.Println("exit                         - Exit messenger")
	fmt.Println()
}

// ProcessCommand handles user commands
func ProcessCommand(m *Messenger, input string) bool {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return true
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "register":
		if len(parts) < 3 {
			fmt.Println("Usage: register <username> <email>")
			return true
		}
		err := m.Register(parts[1], parts[2])
		if err != nil {
			fmt.Printf("Registration failed: %v\n", err)
		} else {
			fmt.Printf("User %s registered successfully!\n", parts[1])
		}

	case "login":
		if len(parts) < 2 {
			fmt.Println("Usage: login <username>")
			return true
		}
		err := m.Login(parts[1])
		if err != nil {
			fmt.Printf("Login failed: %v\n", err)
		} else {
			fmt.Printf("Welcome %s! You are now online.\n", parts[1])
		}

	case "logout":
		err := m.Logout()
		if err != nil {
			fmt.Printf("Logout failed: %v\n", err)
		}

	case "search":
		if len(parts) < 2 {
			fmt.Println("Usage: search <query>")
			return true
		}
		query := strings.Join(parts[1:], " ")
		results := m.SearchUser(query)
		if len(results) == 0 {
			fmt.Println("No users found")
		} else {
			fmt.Printf("Found %d user(s):\n", len(results))
			for _, user := range results {
				status := "🔴"
				if user.Online {
					status = "🟢"
				}
				fmt.Printf("  %s %s (%s)\n", status, user.Username, user.Email)
			}
		}

	case "send":
		if len(parts) < 3 {
			fmt.Println("Usage: send <username> <message>")
			return true
		}
		toUser := parts[1]
		message := strings.Join(parts[2:], " ")
		err := m.SendMessage(toUser, message)
		if err != nil {
			fmt.Printf("Failed to send message: %v\n", err)
		}

	case "chat":
		if len(parts) < 2 {
			fmt.Println("Usage: chat <username>")
			return true
		}
		m.PrintConversation(parts[1])

	case "profile":
		m.PrintProfile()

	case "online":
		onlineUsers := m.ListOnlineUsers()
		if len(onlineUsers) == 0 {
			fmt.Println("No users online")
		} else {
			fmt.Printf("Online users (%d):\n", len(onlineUsers))
			for _, user := range onlineUsers {
				fmt.Printf("  🟢 %s\n", user.Username)
			}
		}

	case "status":
		if len(parts) < 2 {
			fmt.Println("Usage: status <username>")
			return true
		}
		online, err := m.GetUserStatus(parts[1])
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			status := "🔴 Offline"
			if online {
				status = "🟢 Online"
			}
			fmt.Printf("%s is %s\n", parts[1], status)
		}

	case "help":
		PrintHelp()

	case "exit":
		fmt.Println("Goodbye!")
		return false

	default:
		fmt.Println("Unknown command. Type 'help' for available commands.")
	}

	return true
}

func main() {
	messenger := NewMessenger()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("╔════════════════════════════╗")
	fmt.Println("║   Go Messenger v1.0        ║")
	fmt.Println("║   Type 'help' for commands ║")
	fmt.Println("╚════════════════════════════╝")
	fmt.Println()

	for {
		if messenger.curUser != nil {
			fmt.Printf("[%s]> ", messenger.curUser.Username)
		} else {
			fmt.Print("> ")
		}

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if !ProcessCommand(messenger, input) {
			break
		}
	}
}
