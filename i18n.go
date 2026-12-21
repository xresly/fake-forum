package main

// UI string tables. The forum never authenticates anyone: login always
// fails with a generic error and the invite code is always rejected.
// These strings exist purely to make that behaviour look like a real
// small private forum.

type uiStrings struct {
	Tagline         string
	StatsMembers    string
	StatsPosts      string
	StatsOnline     string
	LoginTitle      string
	Username        string
	Password        string
	RememberMe      string
	LoginButton     string
	LoginFailed     string
	NeedLogin       string
	NoAccount       string
	RegisterLink    string
	ForgotLink      string
	RegisterTitle   string
	Email           string
	PasswordConfirm string
	InviteCode      string
	InviteNote      string
	AgreePre        string
	TermsWord       string
	AgreeMid        string
	PrivacyWord     string
	AgreePost       string
	TermsTitle      string
	PrivacyTitle    string
	TermsBody       string
	PrivacyBody     string
	BackToRegister  string
	RegisterButton  string
	HasAccount      string
	LoginLink       string
	ForgotTitle     string
	ForgotNote      string
	ForgotButton    string
	ForgotSent      string
	BackToLogin     string
	ErrUsernameReq  string
	ErrUsernameFmt  string
	ErrEmailReq     string
	ErrEmailFmt     string
	ErrPasswordReq  string
	ErrPasswordFmt  string
	ErrPasswordDiff string
	ErrInviteReq    string
	ErrInviteBad    string
	ErrAgree        string
	ErrCSRF         string
	ErrTooMany      string
	FooterNote      string
	UsernameHint    string
	PasswordHint    string
}

var locales = map[string]uiStrings{
	"ja": {
		Tagline:         "関係者専用コミュニティ",
		StatsMembers:    "登録メンバー",
		StatsPosts:      "投稿",
		StatsOnline:     "現在オンライン",
		LoginTitle:      "ログイン",
		Username:        "ユーザー名",
		Password:        "パスワード",
		RememberMe:      "ログイン状態を保存する",
		LoginButton:     "ログイン",
		LoginFailed:     "ユーザー名またはパスワードが正しくありません。",
		NeedLogin:       "このページを表示するにはログインしてください。",
		NoAccount:       "アカウントをお持ちでない方",
		RegisterLink:    "新規登録（招待制）",
		ForgotLink:      "パスワードをお忘れの方",
		RegisterTitle:   "新規登録",
		Email:           "メールアドレス",
		PasswordConfirm: "パスワード（確認）",
		InviteCode:      "招待コード",
		InviteNote:      "当フォーラムは完全招待制です。招待コードをお持ちの方のみ登録できます。",
		AgreePre:        "",
		TermsWord:       "利用規約",
		AgreeMid:        "と",
		PrivacyWord:     "プライバシーポリシー",
		AgreePost:       "に同意する",
		TermsTitle:      "利用規約",
		PrivacyTitle:    "プライバシーポリシー",
		TermsBody:       "<p>この利用規約（以下「本規約」）は、@@NAME@@（以下「当フォーラム」）の利用条件を定めるものです。利用者は、本規約に同意のうえ当フォーラムを利用するものとします。</p><h2>第1条（適用）</h2><p>本規約は、当フォーラムが提供するすべてのサービスの利用に適用されます。</p><h2>第2条（登録）</h2><p>当フォーラムへの登録は招待制とし、運営の判断により登録を承認しないことがあります。利用者は正確な情報を登録し、自己の責任においてアカウントおよびパスワードを管理するものとします。</p><h2>第3条（禁止事項）</h2><p>利用者は、以下の行為を行ってはなりません。</p><ul><li>法令または公序良俗に違反する行為</li><li>他者の権利、財産、プライバシーを侵害する行為</li><li>スパム、無断の宣伝・勧誘行為</li><li>不正アクセス、またはサービスの運営を妨害する行為</li><li>他人になりすます行為</li><li>その他、運営が不適切と判断する行為</li></ul><h2>第4条（投稿内容）</h2><p>投稿した内容に関する責任は、投稿者本人に帰属します。運営は、必要と判断した場合、予告なく投稿の削除、アカウントの利用停止等の措置を行うことができます。</p><h2>第5条（サービスの変更・中断）</h2><p>運営は、予告なくサービスの内容を変更し、またはその提供を中断・終了することができます。</p><h2>第6条（免責事項）</h2><p>当フォーラムは現状有姿で提供されるものであり、その完全性、正確性、有用性等について一切保証しません。当フォーラムの利用に関連して生じた損害について、運営は一切の責任を負いません。</p><h2>第7条（規約の変更）</h2><p>運営は、必要と判断した場合、本規約を変更することができます。変更後の規約は当フォーラム上に掲示した時点から効力を生じるものとし、変更後に利用を継続した利用者は、変更に同意したものとみなします。</p><p class=\"note\">制定：2025年4月1日</p>",
		PrivacyBody:     "<p>当フォーラムは、サービスの運営に必要な範囲でのみ利用者の情報（登録情報、アクセスログ等）を取得し、取得した情報は運営目的の範囲内でのみ利用します。法令に基づく場合を除き、本人の同意なく第三者に提供することはありません。取得した情報は、漏えい等が生じないよう適切に管理します。</p>",
		BackToRegister:  "登録画面に戻る",
		RegisterButton:  "登録する",
		HasAccount:      "既にアカウントをお持ちの方",
		LoginLink:       "ログイン",
		ForgotTitle:     "パスワードの再設定",
		ForgotNote:      "登録済みのメールアドレスを入力してください。再設定用のリンクをお送りします。",
		ForgotButton:    "再設定メールを送信",
		ForgotSent:      "アカウントが存在する場合、パスワード再設定用のリンクをメールで送信しました。メールをご確認ください。",
		BackToLogin:     "ログインに戻る",
		ErrUsernameReq:  "ユーザー名を入力してください。",
		ErrUsernameFmt:  "ユーザー名は3〜20文字の半角英数字とアンダースコアで入力してください。",
		ErrEmailReq:     "メールアドレスを入力してください。",
		ErrEmailFmt:     "メールアドレスの形式が正しくありません。",
		ErrPasswordReq:  "パスワードを入力してください。",
		ErrPasswordFmt:  "パスワードは8文字以上で入力してください。",
		ErrPasswordDiff: "パスワードが一致しません。",
		ErrInviteReq:    "招待コードを入力してください。",
		ErrInviteBad:    "この招待コードは無効か、既に使用されています。",
		ErrAgree:        "利用規約への同意が必要です。",
		ErrCSRF:         "セッションの有効期限が切れました。もう一度お試しください。",
		ErrTooMany:      "試行回数が多すぎます。しばらく待ってから再度お試しください。",
		FooterNote:      "Community Board System v2.4.1",
		UsernameHint:    "3〜20文字、半角英数字とアンダースコア",
		PasswordHint:    "8文字以上",
	},
	"en": {
		Tagline:         "A private community for members only",
		StatsMembers:    "Members",
		StatsPosts:      "Posts",
		StatsOnline:     "Online now",
		LoginTitle:      "Log in",
		Username:        "Username",
		Password:        "Password",
		RememberMe:      "Remember me",
		LoginButton:     "Log in",
		LoginFailed:     "Incorrect username or password.",
		NeedLogin:       "Please log in to view this page.",
		NoAccount:       "Don't have an account?",
		RegisterLink:    "Register (invite only)",
		ForgotLink:      "Forgot your password?",
		RegisterTitle:   "Create an account",
		Email:           "Email address",
		PasswordConfirm: "Confirm password",
		InviteCode:      "Invite code",
		InviteNote:      "This forum is invite-only. You need a valid invite code to register.",
		AgreePre:        "I agree to the ",
		TermsWord:       "Terms of Service",
		AgreeMid:        " and ",
		PrivacyWord:     "Privacy Policy",
		AgreePost:       "",
		TermsTitle:      "Terms of Service",
		PrivacyTitle:    "Privacy Policy",
		TermsBody:       "<p>These Terms of Service (the \"Terms\") govern your use of @@NAME@@ (the \"Forum\"). By using the Forum, you agree to these Terms.</p><h2>1. Scope</h2><p>These Terms apply to all services provided through the Forum.</p><h2>2. Registration</h2><p>Registration is by invitation only, and applications may be declined at the operators' discretion. You must provide accurate information and are responsible for keeping your account and password secure.</p><h2>3. Prohibited conduct</h2><p>You must not:</p><ul><li>Violate any law or public order and morals</li><li>Infringe the rights, property or privacy of others</li><li>Post spam or unsolicited advertising or solicitation</li><li>Attempt unauthorised access, or interfere with the operation of the Forum</li><li>Impersonate any other person</li><li>Engage in any other conduct the operators deem inappropriate</li></ul><h2>4. User content</h2><p>You are solely responsible for the content you post. The operators may, without prior notice, remove content or suspend accounts where they consider it necessary.</p><h2>5. Changes and suspension of service</h2><p>The operators may change, suspend or discontinue the Forum at any time without prior notice.</p><h2>6. Disclaimer</h2><p>The Forum is provided \"as is\" without warranties of any kind, including as to completeness, accuracy or usefulness. The operators accept no liability for any loss or damage arising from use of the Forum.</p><h2>7. Changes to these Terms</h2><p>The operators may revise these Terms when they consider it necessary. Revised Terms take effect when posted on the Forum, and continued use constitutes acceptance of the revised Terms.</p><p class=\"note\">Effective: 1 April 2025</p>",
		PrivacyBody:     "<p>The Forum collects only the information necessary to operate the service (such as registration details and access logs) and uses it solely for operational purposes. Your information will not be provided to third parties without your consent, except where required by law, and is managed with appropriate safeguards.</p>",
		BackToRegister:  "Back to registration",
		RegisterButton:  "Register",
		HasAccount:      "Already have an account?",
		LoginLink:       "Log in",
		ForgotTitle:     "Reset your password",
		ForgotNote:      "Enter the email address you registered with and we will send you a reset link.",
		ForgotButton:    "Send reset email",
		ForgotSent:      "If an account exists for that email address, we have sent a password reset link. Please check your inbox.",
		BackToLogin:     "Back to log in",
		ErrUsernameReq:  "Please enter a username.",
		ErrUsernameFmt:  "Usernames must be 3-20 characters: letters, digits and underscores.",
		ErrEmailReq:     "Please enter your email address.",
		ErrEmailFmt:     "That email address doesn't look right.",
		ErrPasswordReq:  "Please enter a password.",
		ErrPasswordFmt:  "Passwords must be at least 8 characters.",
		ErrPasswordDiff: "The passwords don't match.",
		ErrInviteReq:    "Please enter your invite code.",
		ErrInviteBad:    "This invite code is invalid or has already been used.",
		ErrAgree:        "You must agree to the Terms of Service.",
		ErrCSRF:         "Your session has expired. Please try again.",
		ErrTooMany:      "Too many attempts. Please wait a while and try again.",
		FooterNote:      "Community Board System v2.4.1",
		UsernameHint:    "3-20 characters, letters, digits and underscores",
		PasswordHint:    "At least 8 characters",
	},
	"zh": {
		Tagline:         "内部成员专用社区",
		StatsMembers:    "注册成员",
		StatsPosts:      "帖子",
		StatsOnline:     "当前在线",
		LoginTitle:      "登录",
		Username:        "用户名",
		Password:        "密码",
		RememberMe:      "记住登录状态",
		LoginButton:     "登录",
		LoginFailed:     "用户名或密码不正确。",
		NeedLogin:       "查看此页面需要先登录。",
		NoAccount:       "还没有账号？",
		RegisterLink:    "注册（邀请制）",
		ForgotLink:      "忘记密码？",
		RegisterTitle:   "注册账号",
		Email:           "邮箱地址",
		PasswordConfirm: "确认密码",
		InviteCode:      "邀请码",
		InviteNote:      "本论坛实行完全邀请制，仅持有有效邀请码的用户可以注册。",
		AgreePre:        "我同意",
		TermsWord:       "服务条款",
		AgreeMid:        "和",
		PrivacyWord:     "隐私政策",
		AgreePost:       "",
		TermsTitle:      "用户协议",
		PrivacyTitle:    "隐私政策",
		TermsBody:       "<p>本用户协议（以下简称「本协议」）规定了 @@NAME@@（以下简称「本论坛」）的使用条件。用户在使用本论坛时，即视为同意本协议。</p><h2>第一条（适用范围）</h2><p>本协议适用于本论坛提供的全部服务。</p><h2>第二条（注册）</h2><p>本论坛实行邀请制，运营方有权不批准注册申请。用户应提供准确的注册信息，并自行负责保管账号和密码。</p><h2>第三条（禁止行为）</h2><p>用户不得从事以下行为：</p><ul><li>违反法律法规或公序良俗的行为</li><li>侵害他人权利、财产或隐私的行为</li><li>发布垃圾信息、未经许可的广告或招揽行为</li><li>非法访问或妨碍本论坛运营的行为</li><li>冒充他人的行为</li><li>其他被运营方认定为不适当的行为</li></ul><h2>第四条（发布内容）</h2><p>用户对自己发布的内容承担全部责任。运营方在认为必要时，有权不经预先通知删除内容或暂停账号。</p><h2>第五条（服务的变更与中断）</h2><p>运营方有权不经预先通知变更服务内容，或中断、终止服务的提供。</p><h2>第六条（免责声明）</h2><p>本论坛按现状提供服务，不对其完整性、准确性、有用性作任何保证。因使用本论坛而产生的任何损失，运营方不承担任何责任。</p><h2>第七条（协议的变更）</h2><p>运营方在认为必要时可以变更本协议。变更后的协议自在本论坛公布时起生效；用户继续使用本论坛的，视为同意变更后的协议。</p><p class=\"note\">制定日期：2025年4月1日</p>",
		PrivacyBody:     "<p>本论坛仅在运营服务所必需的范围内收集用户信息（如注册信息、访问日志等），并仅用于运营目的。除法律法规要求外，未经本人同意不会向第三方提供所收集的信息，并将对其进行妥善管理。</p>",
		BackToRegister:  "返回注册",
		RegisterButton:  "注册",
		HasAccount:      "已有账号？",
		LoginLink:       "去登录",
		ForgotTitle:     "重置密码",
		ForgotNote:      "请输入注册时使用的邮箱地址，我们将发送重置链接。",
		ForgotButton:    "发送重置邮件",
		ForgotSent:      "如果该邮箱对应的账号存在，我们已发送密码重置链接，请查收邮件。",
		BackToLogin:     "返回登录",
		ErrUsernameReq:  "请输入用户名。",
		ErrUsernameFmt:  "用户名需为 3–20 个字符，可用字母、数字和下划线。",
		ErrEmailReq:     "请输入邮箱地址。",
		ErrEmailFmt:     "邮箱地址格式不正确。",
		ErrPasswordReq:  "请输入密码。",
		ErrPasswordFmt:  "密码至少需要 8 个字符。",
		ErrPasswordDiff: "两次输入的密码不一致。",
		ErrInviteReq:    "请输入邀请码。",
		ErrInviteBad:    "该邀请码无效或已被使用。",
		ErrAgree:        "需要同意服务条款才能注册。",
		ErrCSRF:         "会话已过期，请重新提交。",
		ErrTooMany:      "尝试次数过多，请稍后再试。",
		FooterNote:      "Community Board System v2.4.1",
		UsernameHint:    "3–20 个字符，字母、数字和下划线",
		PasswordHint:    "至少 8 个字符",
	}, "zh-TW": {
		Tagline:         "內部成員專用社群",
		StatsMembers:    "註冊成員",
		StatsPosts:      "帖子",
		StatsOnline:     "當前線上",
		LoginTitle:      "登入",
		Username:        "使用者名稱",
		Password:        "密碼",
		RememberMe:      "記住登入狀態",
		LoginButton:     "登入",
		LoginFailed:     "使用者名稱或密碼不正確。",
		NeedLogin:       "檢視此頁面需要先登入。",
		NoAccount:       "還沒有賬號？",
		RegisterLink:    "註冊（邀請制）",
		ForgotLink:      "忘記密碼？",
		RegisterTitle:   "註冊賬號",
		Email:           "郵箱地址",
		PasswordConfirm: "確認密碼",
		InviteCode:      "邀請碼",
		InviteNote:      "本論壇實行完全邀請制，僅持有有效邀請碼的使用者可以註冊。",
		AgreePre:        "我同意",
		TermsWord:       "服務條款",
		AgreeMid:        "和",
		PrivacyWord:     "隱私政策",
		AgreePost:       "",
		TermsTitle:      "使用者協議",
		PrivacyTitle:    "隱私政策",
		TermsBody:       "<p>本使用者協議（以下簡稱「本協議」）規定了 @@NAME@@（以下簡稱「本論壇」）的使用條件。使用者在使用本論壇時，即視為同意本協議。</p><h2>第一條（適用範圍）</h2><p>本協議適用於本論壇提供的全部服務。</p><h2>第二條（註冊）</h2><p>本論壇實行邀請制，運營方有權不批准註冊申請。使用者應提供準確的註冊資訊，並自行負責保管賬號和密碼。</p><h2>第三條（禁止行為）</h2><p>使用者不得從事以下行為：</p><ul><li>違反法律法規或公序良俗的行為</li><li>侵害他人權利、財產或隱私的行為</li><li>釋出垃圾資訊、未經許可的廣告或招攬行為</li><li>非法訪問或妨礙本論壇運營的行為</li><li>冒充他人的行為</li><li>其他被運營方認定為不適當的行為</li></ul><h2>第四條（釋出內容）</h2><p>使用者對自己釋出的內容承擔全部責任。運營方在認為必要時，有權不經預先通知刪除內容或暫停賬號。</p><h2>第五條（服務的變更與中斷）</h2><p>運營方有權不經預先通知變更服務內容，或中斷、終止服務的提供。</p><h2>第六條（免責宣告）</h2><p>本論壇按現狀提供服務，不對其完整性、準確性、有用性作任何保證。因使用本論壇而產生的任何損失，運營方不承擔任何責任。</p><h2>第七條（協議的變更）</h2><p>運營方在認為必要時可以變更本協議。變更後的協議自在本論壇公佈時起生效；使用者繼續使用本論壇的，視為同意變更後的協議。</p><p class=\"note\">制定日期：2025年4月1日</p>",
		PrivacyBody:     "<p>本論壇僅在運營服務所必需的範圍內收集使用者資訊（如註冊資訊、訪問日誌等），並僅用於運營目的。除法律法規要求外，未經本人同意不會向第三方提供所收集的資訊，並將對其進行妥善管理。</p>",
		BackToRegister:  "返回註冊",
		RegisterButton:  "註冊",
		HasAccount:      "已有賬號？",
		LoginLink:       "去登入",
		ForgotTitle:     "重置密碼",
		ForgotNote:      "請輸入註冊時使用的郵箱地址，我們將傳送重置連結。",
		ForgotButton:    "傳送重置郵件",
		ForgotSent:      "如果該郵箱對應的賬號存在，我們已傳送密碼重置連結，請查收郵件。",
		BackToLogin:     "返回登入",
		ErrUsernameReq:  "請輸入使用者名稱。",
		ErrUsernameFmt:  "使用者名稱需為 3–20 個字元，可用字母、數字和下劃線。",
		ErrEmailReq:     "請輸入郵箱地址。",
		ErrEmailFmt:     "郵箱地址格式不正確。",
		ErrPasswordReq:  "請輸入密碼。",
		ErrPasswordFmt:  "密碼至少需要 8 個字元。",
		ErrPasswordDiff: "兩次輸入的密碼不一致。",
		ErrInviteReq:    "請輸入邀請碼。",
		ErrInviteBad:    "該邀請碼無效或已被使用。",
		ErrAgree:        "需要同意服務條款才能註冊。",
		ErrCSRF:         "會話已過期，請重新提交。",
		ErrTooMany:      "嘗試次數過多，請稍後再試。",
		FooterNote:      "Community Board System v2.4.1",
		UsernameHint:    "3–20 個字元，字母、數字和下劃線",
		PasswordHint:    "至少 8 個字元",
	},
}
