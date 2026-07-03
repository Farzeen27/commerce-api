CREATE SEQUENCE IF NOT EXISTS commerce.addressinfo_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.banner_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.bannerdetails_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.cartinfo_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.cartitem_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.category_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;


CREATE SEQUENCE IF NOT EXISTS commerce.collection_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.orderinfo_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.orderitem_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.productinfo_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.variant_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.review_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.userinfo_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE SEQUENCE IF NOT EXISTS commerce.wishlist_id_sequence
    INCREMENT 1
    START 100000
    MINVALUE 100000
    MAXVALUE 99999999999999999
    CACHE 100;

CREATE TABLE IF NOT EXISTS commerce.addressinfo (
    id BIGINT NOT NULL DEFAULT nextval('commerce.addressinfo_id_sequence'),
    userid  VARCHAR NOT NULL DEFAULT '',
    label  VARCHAR NOT NULL DEFAULT '',
    addressline1  VARCHAR NOT NULL DEFAULT '',
    addressline2  VARCHAR NOT NULL DEFAULT '',
    city  VARCHAR NOT NULL DEFAULT '',
    "state"  VARCHAR NOT NULL DEFAULT '',
    postalcode  VARCHAR NOT NULL DEFAULT '',
    country  VARCHAR NOT NULL DEFAULT '',
    deleted INT NOT NULL DEFAULT 0,
    "primary" INT NOT NULL DEFAULT 0,
    phonenumber  VARCHAR NOT NULL DEFAULT '',
    secondarynumber  VARCHAR NOT NULL DEFAULT '',
    createddate  VARCHAR NOT NULL DEFAULT '',
    createdtime  VARCHAR NOT NULL DEFAULT '',
    modifieddate  VARCHAR NOT NULL DEFAULT '',
    modifiedtime  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT addressinfo_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.banner (
    id BIGINT NOT NULL DEFAULT nextval('commerce.banner_id_sequence'),
    title  VARCHAR NOT NULL DEFAULT '',
    deleted INT NOT NULL DEFAULT 0,
    createddate  VARCHAR NOT NULL DEFAULT '',
    createdtime  VARCHAR NOT NULL DEFAULT '',
    modifieddate  VARCHAR NOT NULL DEFAULT '',
    modifiedtime  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT banner_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.bannerdetails (
    id BIGINT NOT NULL DEFAULT nextval('commerce.bannerdetails_id_sequence'),
    bannerid  VARCHAR NOT NULL DEFAULT '',
    "url"  VARCHAR NOT NULL DEFAULT '',
    redirecturl  VARCHAR NOT NULL DEFAULT '',
    "type"  VARCHAR NOT NULL DEFAULT '',
    movingtext  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT bannerdetails_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.cartinfo (
    id BIGINT NOT NULL DEFAULT nextval('commerce.cartinfo_id_sequence'),
    userid  VARCHAR NOT NULL DEFAULT '',
    createddate  VARCHAR NOT NULL DEFAULT '',
    createdtime  VARCHAR NOT NULL DEFAULT '',
    modifieddate  VARCHAR NOT NULL DEFAULT '',
    modifiedtime  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT cartinfo_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.cartitem (
    id BIGINT NOT NULL DEFAULT nextval('commerce.cartitem_id_sequence'),
    cartid  VARCHAR NOT NULL DEFAULT '',
    productid  VARCHAR NOT NULL DEFAULT '',
    variantid  VARCHAR NOT NULL DEFAULT '',
    quantity INT NOT NULL DEFAULT 0,
    price float8 DEFAULT 0 NOT NULL,
    CONSTRAINT cartitem_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.category (
    id BIGINT NOT NULL DEFAULT nextval('commerce.category_id_sequence'),
    "name"  VARCHAR NOT NULL DEFAULT '',
    imageurl  VARCHAR NOT NULL DEFAULT '',
    sortorder INT NOT NULL DEFAULT 0,
    tagline  VARCHAR NOT NULL DEFAULT '',
    deleted INT NOT NULL DEFAULT 0,
    createddate  VARCHAR NOT NULL DEFAULT '',
    createdtime  VARCHAR NOT NULL DEFAULT '',
    modifieddate  VARCHAR NOT NULL DEFAULT '',
    modifiedtime  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT category_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.collection (
    id BIGINT NOT NULL DEFAULT nextval('commerce.collection_id_sequence'),
    "name"  VARCHAR NOT NULL DEFAULT '',
    imageurl  VARCHAR NOT NULL DEFAULT '',
    deleted INT NOT NULL DEFAULT 0,
    tagline  VARCHAR NOT NULL DEFAULT '',
    createddate  VARCHAR NOT NULL DEFAULT '',
    createdtime  VARCHAR NOT NULL DEFAULT '',
    modifieddate  VARCHAR NOT NULL DEFAULT '',
    modifiedtime  VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT collection_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.orderinfo (
    id BIGINT NOT NULL DEFAULT nextval('commerce.orderinfo_id_sequence'),
    userid   VARCHAR NOT NULL DEFAULT '',
    username   VARCHAR NOT NULL DEFAULT '',
    email   VARCHAR NOT NULL DEFAULT '',
    addressline1   VARCHAR NOT NULL DEFAULT '',
    addressline2   VARCHAR NOT NULL DEFAULT '',
    city   VARCHAR NOT NULL DEFAULT '',
    state   VARCHAR NOT NULL DEFAULT '',
    postalcode   VARCHAR NOT NULL DEFAULT '',
    country   VARCHAR NOT NULL DEFAULT '',
    paymentmethod   VARCHAR NOT NULL DEFAULT '',
    paymentprovider   VARCHAR NOT NULL DEFAULT '',
    paymentstatus   VARCHAR NOT NULL DEFAULT '',
    subtotal  float8 DEFAULT 0 NOT NULL,
    tax  float8 DEFAULT 0 NOT NULL,
    shipping  float8 DEFAULT 0 NOT NULL,
    total  float8 DEFAULT 0 NOT NULL,
    currency VARCHAR NOT NULL DEFAULT '',
    cartid VARCHAR NOT NULL DEFAULT '',
    notes VARCHAR NOT NULL DEFAULT '',
    status VARCHAR NOT NULL DEFAULT '',
    phonenumber VARCHAR NOT NULL DEFAULT '',
    secondarynumber VARCHAR NOT NULL DEFAULT '',
    razorpayorderid VARCHAR NOT NULL DEFAULT '',
    razorpaypaymentid VARCHAR NOT NULL DEFAULT '',
    razorpaysignature VARCHAR NOT NULL DEFAULT '',
    createddate VARCHAR NOT NULL DEFAULT '',
    createdtime VARCHAR NOT NULL DEFAULT '',
    modifieddate VARCHAR NOT NULL DEFAULT '',
    modifiedtime VARCHAR NOT NULL DEFAULT '',
    deliverystatus VARCHAR NOT NULL DEFAULT '',
    trackingnumber VARCHAR NOT NULL DEFAULT '',
    couriername VARCHAR NOT NULL DEFAULT '',
    estimateddelivery VARCHAR NOT NULL DEFAULT '',
    delivereddate VARCHAR NOT NULL DEFAULT '',
    deliveredtime VARCHAR NOT NULL DEFAULT '',
    refundid VARCHAR NOT NULL DEFAULT '',
    refundamount VARCHAR NOT NULL DEFAULT '',
    CONSTRAINT orderinfo_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.orderitem (
    id BIGINT NOT NULL DEFAULT nextval('commerce.orderitem_id_sequence'),
    orderid VARCHAR NOT NULL DEFAULT '',
    productid  VARCHAR NOT NULL DEFAULT '',
    variantid  VARCHAR NOT NULL DEFAULT '',
    quantity INT NOT NULL DEFAULT 0,
    unitprice float8 DEFAULT 0 NOT NULL,
    linetotal float8 DEFAULT 0 NOT NULL,
    CONSTRAINT orderitem_pkey PRIMARY KEY (id)
);

CREATE TABLE commerce.productinfo (
    id BIGINT NOT NULL DEFAULT nextval('commerce.productinfo_id_sequence'),
	name varchar(155) DEFAULT ''::character varying NOT NULL,
	categoryid varchar(155) DEFAULT ''::character varying NOT NULL,
	categoryname varchar(155) DEFAULT ''::character varying NOT NULL,
	baseprice float8 DEFAULT 0 NOT NULL,
    totalstock int4 DEFAULT 0 NOT NULL,
    stockstatus varchar(155) DEFAULT ''::character varying NOT NULL,
	description varchar(155) DEFAULT ''::character varying NOT NULL,
	sku varchar(155) DEFAULT ''::character varying NOT NULL,
	barcode varchar(155) DEFAULT ''::character varying NOT NULL,
	saleprice float8 DEFAULT 0 NOT NULL,
    costprice float8 DEFAULT 0 NOT NULL,
    weight float8 DEFAULT 0 NOT NULL,
    allowbackorders int4 DEFAULT 0 NOT NULL,
    tags varchar(155) DEFAULT ''::character varying NOT NULL,
    shippingclass varchar(155) DEFAULT ''::character varying NOT NULL,
    returnwindow varchar(155) DEFAULT ''::character varying NOT NULL,
    warrantyperiod varchar(155) DEFAULT ''::character varying NOT NULL,
    warrantydetails varchar(155) DEFAULT ''::character varying NOT NULL,    
    imageurl TEXT[] DEFAULT ARRAY[]::TEXT[],
    videourl varchar(155) DEFAULT ''::character varying NOT NULL,
	createddate varchar(155) DEFAULT ''::character varying NOT NULL,
	createdtime varchar(155) DEFAULT ''::character varying NOT NULL,
    modifieddate varchar(155) DEFAULT ''::character varying NOT NULL,
	modifiedtime varchar(155) DEFAULT ''::character varying NOT NULL,
    deleted int4 DEFAULT 0 NOT NULL,
	CONSTRAINT productinfo_pkey PRIMARY KEY (id)
);

CREATE TABLE commerce.variant (
	id BIGINT NOT NULL DEFAULT nextval('commerce.variant_id_sequence'),
	productid varchar(155) DEFAULT ''::character varying NOT NULL,
	sku varchar(155) DEFAULT ''::character varying NOT NULL,
	variantname varchar(155) DEFAULT ''::character varying NOT NULL,
	regprice float8 DEFAULT 0 NOT NULL,
    saleprice float8 DEFAULT 0 NOT NULL,
    costprice float8 DEFAULT 0 NOT NULL,
    stock int4 DEFAULT 0 NOT NULL,
    stockthreshold int4 DEFAULT 0 NOT NULL,
    imageurl TEXT[] DEFAULT ARRAY[]::TEXT[],
    CONSTRAINT variant_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.review (
    id BIGINT NOT NULL DEFAULT nextval('commerce.review_id_sequence'),
    productid VARCHAR NOT NULL DEFAULT '',
    userid VARCHAR NOT NULL DEFAULT '',
    username VARCHAR(155) NOT NULL DEFAULT '',
    rating INT NOT NULL DEFAULT 0,
    title VARCHAR(155) NOT NULL DEFAULT '',
    review VARCHAR(155) NOT NULL DEFAULT '',
    imageurl TEXT[] DEFAULT ARRAY[]::TEXT[],
    deleted INT NOT NULL DEFAULT 0,
    createddate VARCHAR(155) NOT NULL DEFAULT '',
    createdtime VARCHAR(155) NOT NULL DEFAULT '',
    modifieddate VARCHAR(155) NOT NULL DEFAULT '',
    modifiedtime VARCHAR(155) NOT NULL DEFAULT '',
    CONSTRAINT review_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS commerce.userinfo
(
    id bigint NOT NULL DEFAULT nextval('commerce.userinfo_id_sequence'::regclass),
    "name" character varying COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    email character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    "password" character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    "admin" integer NOT NULL DEFAULT 0,
    createddate character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    createdtime character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    modifieddate character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    modifiedtime character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    CONSTRAINT userinfo_pkey PRIMARY KEY (id),
    CONSTRAINT unique_email UNIQUE (email)
)

CREATE TABLE IF NOT EXISTS commerce.wishlist
(
    id bigint NOT NULL DEFAULT nextval('commerce.wishlist_id_sequence'::regclass),
    productid character varying COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    userid character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    deleted integer NOT NULL DEFAULT 0,
    createddate character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    createdtime character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    modifieddate character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    modifiedtime character varying(155) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    CONSTRAINT wishlist_pkey PRIMARY KEY (id)
)