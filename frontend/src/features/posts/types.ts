export interface PostAuthor {
  id: string;
  username: string;
  display_name: string;
  avatar_key: string;
}

export interface Post {
  id: string;
  image_url: string;
  caption: string;
  captured_at: string;
  created_at: string;
  author: PostAuthor;
  is_mine: boolean;
  /** 本人の投稿にだけ返る */
  location: { latitude: number; longitude: number } | null;
}

export interface PostList {
  posts: Post[];
  next_cursor: string | null;
}

export interface UploadUrl {
  object_key: string;
  upload_url: string;
  method: string;
  headers: Record<string, string>;
  expires_at: string;
}

export interface CreatePostInput {
  image_key: string;
  caption: string;
  captured_at: string;
  latitude?: number;
  longitude?: number;
}

/** 投稿する画像（端末のURI と 種類・サイズ） */
export interface PickedImage {
  uri: string;
  mimeType: string;
  width: number;
  height: number;
}
