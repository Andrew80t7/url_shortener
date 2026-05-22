from datetime import datetime
from pydantic import BaseModel, HttpUrl


class UrlBase(BaseModel):
    original_url: HttpUrl


class UrlCreate(UrlBase):
    pass


class UrlRead(UrlBase):
    id: int
    original_url: HttpUrl
    # short_key: int
    click_count: int
    short_key: str
    created_at: datetime
    user_id: int

    model_config = {"from_attributes": True}
