-- Amostra do dataset Qdrant/hm_ecommerce_products, para a API e a coleção do
-- Postman funcionarem num banco recém-criado. ON CONFLICT mantém o que já existir.
INSERT INTO product (article_id, product_code, prod_name, product_type_no, product_type_name, image_url) VALUES
    ('0108775015', '0108775', 'Strap top', 253, 'Vest top', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/010/0108775015.jpg'),
    ('0108775044', '0108775', 'Strap top', 253, 'Vest top', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/010/0108775044.jpg'),
    ('0110065001', '0110065', 'OP T-shirt (Idro)', 306, 'Bra', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0110065001.jpg'),
    ('0111565001', '0111565', '20 den 1p Stockings', 304, 'Underwear Tights', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0111565001.jpg'),
    ('0111565003', '0111565', '20 den 1p Stockings', 302, 'Socks', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0111565003.jpg'),
    ('0111586001', '0111586', 'Shape Up 30 den 1p Tights', 273, 'Leggings/Tights', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0111586001.jpg'),
    ('0112679048', '0112679', 'SWEATSHIRT  OC', 252, 'Sweater', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0112679048.jpg'),
    ('0114428026', '0114428', 'Alice BANDEAU 2-p', 306, 'Bra', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0114428026.jpg'),
    ('0116379047', '0116379', 'Frugan longsleeve', 254, 'Top', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0116379047.jpg'),
    ('0118458003', '0118458', 'Jerry jogger bottoms', 272, 'Trousers', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/011/0118458003.jpg'),
    ('0120129001', '0120129', 'Babette long', 273, 'Leggings/Tights', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/012/0120129001.jpg'),
    ('0126589006', '0126589', '2p Claw', 72, 'Hair clip', 'https://qdrant-nextjs-demo-product-images.s3.us-east-1.amazonaws.com/images/012/0126589006.jpg')
ON CONFLICT (article_id) DO NOTHING;
