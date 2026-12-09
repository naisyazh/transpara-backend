--
-- PostgreSQL database dump
--

\restrict MGWxPeLFGhCszeRWn7xoAljU0zzSQ5ZE0Qe0CmJytmJRENCR5zNuXmUmr80nflV

-- Dumped from database version 18.2
-- Dumped by pg_dump version 18.2

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: budgets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.budgets (
    id bigint NOT NULL,
    name character varying(150) NOT NULL,
    description text,
    max_amount numeric(15,2) NOT NULL,
    start_date date NOT NULL,
    end_date date NOT NULL,
    created_by bigint NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_budgets_amount CHECK ((max_amount > (0)::numeric)),
    CONSTRAINT chk_budgets_period CHECK ((end_date >= start_date))
);


--
-- Name: COLUMN budgets.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.budgets.name IS 'Nama pos anggaran atau kegiatan';


--
-- Name: COLUMN budgets.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.budgets.description IS 'Keterangan tambahan (opsional)';


--
-- Name: COLUMN budgets.max_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.budgets.max_amount IS 'Batas maksimal dana untuk pos ini';


--
-- Name: COLUMN budgets.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.budgets.created_by IS 'ID bendahara pembuat pos';


--
-- Name: budgets_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.budgets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: budgets_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.budgets_id_seq OWNED BY public.budgets.id;


--
-- Name: categories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.categories (
    id bigint NOT NULL,
    name character varying(100) NOT NULL,
    type character varying(10) NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_category_type CHECK (((type)::text = ANY ((ARRAY['income'::character varying, 'expense'::character varying])::text[])))
);


--
-- Name: categories_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.categories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: categories_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.categories_id_seq OWNED BY public.categories.id;


--
-- Name: expense_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_requests (
    id bigint NOT NULL,
    budget_id bigint NOT NULL,
    requested_by bigint NOT NULL,
    title character varying(150) NOT NULL,
    amount numeric(15,2) NOT NULL,
    reason text NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    yes_votes integer DEFAULT 0 NOT NULL,
    no_votes integer DEFAULT 0 NOT NULL,
    decided_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_er_amount CHECK ((amount > (0)::numeric)),
    CONSTRAINT chk_er_no_votes CHECK ((no_votes >= 0)),
    CONSTRAINT chk_er_status CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying])::text[]))),
    CONSTRAINT chk_er_yes_votes CHECK ((yes_votes >= 0))
);


--
-- Name: expense_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.expense_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: expense_requests_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.expense_requests_id_seq OWNED BY public.expense_requests.id;


--
-- Name: expense_votes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_votes (
    id bigint NOT NULL,
    expense_request_id bigint NOT NULL,
    user_id bigint NOT NULL,
    vote character varying(3) NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_ev_vote CHECK (((vote)::text = ANY ((ARRAY['yes'::character varying, 'no'::character varying])::text[])))
);


--
-- Name: expense_votes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.expense_votes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: expense_votes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.expense_votes_id_seq OWNED BY public.expense_votes.id;


--
-- Name: login_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.login_attempts (
    id bigint NOT NULL,
    email character varying(255) NOT NULL,
    attempts integer DEFAULT 1 NOT NULL,
    blocked_until timestamp without time zone,
    last_attempt_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: login_attempts_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.login_attempts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: login_attempts_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.login_attempts_id_seq OWNED BY public.login_attempts.id;


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    title character varying(255) NOT NULL,
    message text NOT NULL,
    notification_type character varying(50) NOT NULL,
    related_id bigint,
    is_read boolean DEFAULT false NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: notifications_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.notifications_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: notifications_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.notifications_id_seq OWNED BY public.notifications.id;


--
-- Name: otp_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.otp_tokens (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    otp_hash character varying(255) NOT NULL,
    expires_at timestamp without time zone NOT NULL,
    is_used boolean DEFAULT false NOT NULL,
    attempt_count smallint DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: COLUMN otp_tokens.otp_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.otp_tokens.otp_hash IS 'bcrypt hash dari OTP 6 digit';


--
-- Name: COLUMN otp_tokens.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.otp_tokens.expires_at IS 'Waktu kadaluarsa OTP (5 menit)';


--
-- Name: COLUMN otp_tokens.is_used; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.otp_tokens.is_used IS 'FALSE = belum dipakai, TRUE = sudah dipakai';


--
-- Name: COLUMN otp_tokens.attempt_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.otp_tokens.attempt_count IS 'Jumlah percobaan verifikasi yang salah';


--
-- Name: otp_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.otp_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: otp_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.otp_tokens_id_seq OWNED BY public.otp_tokens.id;


--
-- Name: password_reset_otps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.password_reset_otps (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    otp_hash character varying(255) NOT NULL,
    expires_at timestamp without time zone NOT NULL,
    is_used boolean DEFAULT false NOT NULL,
    attempt_count integer DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: password_reset_otps_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.password_reset_otps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: password_reset_otps_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.password_reset_otps_id_seq OWNED BY public.password_reset_otps.id;


--
-- Name: refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.refresh_tokens (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    token character varying(255) NOT NULL,
    expired_at timestamp without time zone NOT NULL,
    is_used boolean DEFAULT false NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: refresh_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.refresh_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: refresh_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.refresh_tokens_id_seq OWNED BY public.refresh_tokens.id;


--
-- Name: token_blacklist; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.token_blacklist (
    id bigint NOT NULL,
    token text NOT NULL,
    expired_at timestamp without time zone NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: token_blacklist_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.token_blacklist_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: token_blacklist_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.token_blacklist_id_seq OWNED BY public.token_blacklist.id;


--
-- Name: transactions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.transactions (
    id bigint NOT NULL,
    category_id bigint NOT NULL,
    created_by bigint NOT NULL,
    expense_request_id bigint,
    type character varying(10) NOT NULL,
    amount numeric(15,2) NOT NULL,
    description character varying(255) NOT NULL,
    transaction_date date NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_tx_amount CHECK ((amount > (0)::numeric)),
    CONSTRAINT chk_tx_type CHECK (((type)::text = ANY ((ARRAY['income'::character varying, 'expense'::character varying])::text[]))),
    CONSTRAINT chk_tx_type_request CHECK (((((type)::text = 'expense'::text) AND (expense_request_id IS NOT NULL)) OR (((type)::text = 'income'::text) AND (expense_request_id IS NULL))))
);


--
-- Name: transactions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.transactions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: transactions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.transactions_id_seq OWNED BY public.transactions.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    name character varying(100) NOT NULL,
    email character varying(255) NOT NULL,
    password_hash character varying(255) NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    is_verified boolean DEFAULT false NOT NULL,
    role character varying(20) DEFAULT 'anggota'::character varying NOT NULL,
    phone character varying(20) DEFAULT NULL::character varying,
    CONSTRAINT chk_users_role CHECK (((role)::text = ANY ((ARRAY['anggota'::character varying, 'bendahara'::character varying])::text[])))
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: budgets id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.budgets ALTER COLUMN id SET DEFAULT nextval('public.budgets_id_seq'::regclass);


--
-- Name: categories id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories ALTER COLUMN id SET DEFAULT nextval('public.categories_id_seq'::regclass);


--
-- Name: expense_requests id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_requests ALTER COLUMN id SET DEFAULT nextval('public.expense_requests_id_seq'::regclass);


--
-- Name: expense_votes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_votes ALTER COLUMN id SET DEFAULT nextval('public.expense_votes_id_seq'::regclass);


--
-- Name: login_attempts id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_attempts ALTER COLUMN id SET DEFAULT nextval('public.login_attempts_id_seq'::regclass);


--
-- Name: notifications id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications ALTER COLUMN id SET DEFAULT nextval('public.notifications_id_seq'::regclass);


--
-- Name: otp_tokens id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.otp_tokens ALTER COLUMN id SET DEFAULT nextval('public.otp_tokens_id_seq'::regclass);


--
-- Name: password_reset_otps id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.password_reset_otps ALTER COLUMN id SET DEFAULT nextval('public.password_reset_otps_id_seq'::regclass);


--
-- Name: refresh_tokens id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens ALTER COLUMN id SET DEFAULT nextval('public.refresh_tokens_id_seq'::regclass);


--
-- Name: token_blacklist id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.token_blacklist ALTER COLUMN id SET DEFAULT nextval('public.token_blacklist_id_seq'::regclass);


--
-- Name: transactions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions ALTER COLUMN id SET DEFAULT nextval('public.transactions_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Data for Name: budgets; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.budgets (id, name, description, max_amount, start_date, end_date, created_by, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: categories; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.categories (id, name, type, created_at, updated_at) FROM stdin;
1	Iuran Anggota	income	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
2	Donasi	income	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
3	Lain-lain	income	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
4	Konsumsi	expense	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
5	Perlengkapan	expense	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
6	Kegiatan	expense	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
7	Lain-lain	expense	2026-12-09 13:25:37.928484	2026-12-09 13:25:37.928484
\.


--
-- Data for Name: expense_requests; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.expense_requests (id, budget_id, requested_by, title, amount, reason, status, yes_votes, no_votes, decided_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: expense_votes; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.expense_votes (id, expense_request_id, user_id, vote, created_at) FROM stdin;
\.


--
-- Data for Name: login_attempts; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.login_attempts (id, email, attempts, blocked_until, last_attempt_at, created_at) FROM stdin;
\.


--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.notifications (id, user_id, title, message, notification_type, related_id, is_read, created_at) FROM stdin;
\.


--
-- Data for Name: otp_tokens; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.otp_tokens (id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at) FROM stdin;
1	1	$2a$10$Uuwfba87d2Ph.9Z6nRpW4uN7NtGTs7D8mUDrhgRH8q57NaCJg6ccq	2026-12-09 13:34:37.52578	t	0	2026-12-09 13:29:37.527259
2	2	$2a$10$Jj1gxazCHMJFglwa5lO7k.ojwP2f61pumOvx3t3tjxh8..xYdux3W	2026-12-09 13:37:03.167587	t	0	2026-12-09 13:32:03.169091
3	3	$2a$10$xz8He4.3YlhiVgKrAV5vJOgiGt6qA.EKZ4ghsKMt.VVvZjfri4pgW	2026-12-09 13:39:54.26265	t	0	2026-12-09 13:34:54.263607
4	4	$2a$10$fi9T7GYymOY6bJ8CfGGydODlLepN0D60B0gOOW2960lnSbfjgy9Fu	2026-12-09 13:42:35.984554	t	0	2026-12-09 13:37:35.985884
5	5	$2a$10$KWqFDd8SSc4sPL4HmPduheKBR/8ZJSg.OVqsQTbhP/OVDAvuuW/H6	2026-12-09 13:44:49.906942	f	0	2026-12-09 13:39:49.907928
\.


--
-- Data for Name: password_reset_otps; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.password_reset_otps (id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at) FROM stdin;
\.


--
-- Data for Name: refresh_tokens; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.refresh_tokens (id, user_id, token, expired_at, is_used, created_at) FROM stdin;
\.


--
-- Data for Name: token_blacklist; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.token_blacklist (id, token, expired_at, created_at) FROM stdin;
\.


--
-- Data for Name: transactions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.transactions (id, category_id, created_by, expense_request_id, type, amount, description, transaction_date, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.users (id, name, email, password_hash, created_at, updated_at, is_verified, role, phone) FROM stdin;
1	Bendahara BEM UNAIR	aicunair2025@gmail.com	$2a$10$4D8txIf8/8C1zkULdu3wgugWo5RTPAfLuxQM1mJUqAQz8S7120juK	2026-12-09 13:29:37.412794	2026-12-09 13:29:37.412794	t	anggota	\N
2	Ketua Pelaksana AIC	bunga.lala.sal-2024@vokasi.unair.ac.id	$2a$10$e5tiecm3OI0FtJpFM7/AO.Foi9kMv.8F/FMEcl0fKRmXus554Wu9q	2026-12-09 13:32:03.059203	2026-12-09 13:32:03.059203	t	anggota	\N
3	Koordinator Acara International Conference	decul558@gmail.com	$2a$10$U3SHNdq3YjOI3XEfLv25uegEvgCxYdQPqJlaI.bLivj8FurKQ.0S.	2026-12-09 13:34:54.144876	2026-12-09 13:34:54.144876	t	anggota	\N
4	Koordinator Sponsor	bungalalasalsabila@gmail.com	$2a$10$TJApQi9lbfM7iM16UZ8/s.WeBjVHZqVY5hrByoq/zFGRrOW5.otX6	2026-12-09 13:37:35.875799	2026-12-09 13:37:35.875799	t	anggota	\N
5	Koordinator Perlengkapan	jagawana.4.0@gmail.com	$2a$10$icnet9BTZvwWJTkc8A9RL.0ZiaAGqviDXouua4hSyVAxvXTvJa8MS	2026-12-09 13:39:49.796888	2026-12-09 13:39:49.796888	f	anggota	\N
\.


--
-- Name: budgets_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.budgets_id_seq', 1, false);


--
-- Name: categories_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.categories_id_seq', 7, true);


--
-- Name: expense_requests_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.expense_requests_id_seq', 1, false);


--
-- Name: expense_votes_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.expense_votes_id_seq', 1, false);


--
-- Name: login_attempts_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.login_attempts_id_seq', 1, false);


--
-- Name: notifications_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.notifications_id_seq', 1, false);


--
-- Name: otp_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.otp_tokens_id_seq', 5, true);


--
-- Name: password_reset_otps_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.password_reset_otps_id_seq', 1, false);


--
-- Name: refresh_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.refresh_tokens_id_seq', 1, false);


--
-- Name: token_blacklist_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.token_blacklist_id_seq', 1, false);


--
-- Name: transactions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.transactions_id_seq', 1, false);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.users_id_seq', 5, true);


--
-- Name: budgets budgets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.budgets
    ADD CONSTRAINT budgets_pkey PRIMARY KEY (id);


--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: expense_requests expense_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_requests
    ADD CONSTRAINT expense_requests_pkey PRIMARY KEY (id);


--
-- Name: expense_votes expense_votes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_votes
    ADD CONSTRAINT expense_votes_pkey PRIMARY KEY (id);


--
-- Name: login_attempts login_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_attempts
    ADD CONSTRAINT login_attempts_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: otp_tokens otp_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.otp_tokens
    ADD CONSTRAINT otp_tokens_pkey PRIMARY KEY (id);


--
-- Name: password_reset_otps password_reset_otps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.password_reset_otps
    ADD CONSTRAINT password_reset_otps_pkey PRIMARY KEY (id);


--
-- Name: refresh_tokens refresh_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id);


--
-- Name: token_blacklist token_blacklist_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.token_blacklist
    ADD CONSTRAINT token_blacklist_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);


--
-- Name: categories uq_category_name_type; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT uq_category_name_type UNIQUE (name, type);


--
-- Name: login_attempts uq_login_attempts_email; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_attempts
    ADD CONSTRAINT uq_login_attempts_email UNIQUE (email);


--
-- Name: refresh_tokens uq_refresh_tokens_token; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT uq_refresh_tokens_token UNIQUE (token);


--
-- Name: transactions uq_tx_expense_request; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT uq_tx_expense_request UNIQUE (expense_request_id);


--
-- Name: expense_votes uq_vote_once; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_votes
    ADD CONSTRAINT uq_vote_once UNIQUE (expense_request_id, user_id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_budgets_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_budgets_created_by ON public.budgets USING btree (created_by);


--
-- Name: idx_er_budget; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_er_budget ON public.expense_requests USING btree (budget_id);


--
-- Name: idx_er_requested_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_er_requested_by ON public.expense_requests USING btree (requested_by);


--
-- Name: idx_er_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_er_status ON public.expense_requests USING btree (status);


--
-- Name: idx_ev_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ev_user_id ON public.expense_votes USING btree (user_id);


--
-- Name: idx_notifications_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_id ON public.notifications USING btree (user_id);


--
-- Name: idx_notifications_user_read; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_read ON public.notifications USING btree (user_id, is_read);


--
-- Name: idx_otp_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_otp_user_id ON public.otp_tokens USING btree (user_id);


--
-- Name: idx_password_reset_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_password_reset_user ON public.password_reset_otps USING btree (user_id);


--
-- Name: idx_refresh_tokens_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refresh_tokens_user ON public.refresh_tokens USING btree (user_id);


--
-- Name: idx_token_blacklist_expired; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_token_blacklist_expired ON public.token_blacklist USING btree (expired_at);


--
-- Name: idx_tx_category; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tx_category ON public.transactions USING btree (category_id);


--
-- Name: idx_tx_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tx_created_by ON public.transactions USING btree (created_by);


--
-- Name: idx_tx_type_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tx_type_date ON public.transactions USING btree (type, transaction_date);


--
-- Name: uq_users_email; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_users_email ON public.users USING btree (email);


--
-- Name: budgets fk_budgets_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.budgets
    ADD CONSTRAINT fk_budgets_user FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: expense_requests fk_er_budget; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_requests
    ADD CONSTRAINT fk_er_budget FOREIGN KEY (budget_id) REFERENCES public.budgets(id);


--
-- Name: expense_requests fk_er_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_requests
    ADD CONSTRAINT fk_er_user FOREIGN KEY (requested_by) REFERENCES public.users(id);


--
-- Name: expense_votes fk_ev_request; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_votes
    ADD CONSTRAINT fk_ev_request FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id) ON DELETE CASCADE;


--
-- Name: expense_votes fk_ev_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_votes
    ADD CONSTRAINT fk_ev_user FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: notifications fk_notifications_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: otp_tokens fk_otp_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.otp_tokens
    ADD CONSTRAINT fk_otp_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: password_reset_otps fk_password_reset_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.password_reset_otps
    ADD CONSTRAINT fk_password_reset_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: refresh_tokens fk_refresh_tokens_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: transactions fk_tx_category; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT fk_tx_category FOREIGN KEY (category_id) REFERENCES public.categories(id);


--
-- Name: transactions fk_tx_expense_request; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT fk_tx_expense_request FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);


--
-- Name: transactions fk_tx_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT fk_tx_user FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- PostgreSQL database dump complete
--

\unrestrict MGWxPeLFGhCszeRWn7xoAljU0zzSQ5ZE0Qe0CmJytmJRENCR5zNuXmUmr80nflV

