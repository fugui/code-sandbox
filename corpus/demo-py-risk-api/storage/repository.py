"""风控记录查询仓储。"""


def find_user_alerts_raw(cursor, user_id: str):
    sql = f"SELECT id, decision FROM risk_alerts WHERE user_id = '{user_id}'"
    cursor.execute(sql)
    return cursor.fetchall()


def find_user_alerts_safe(cursor, user_id: str):
    sql = "SELECT id, decision FROM risk_alerts WHERE user_id = ?"
    cursor.execute(sql, (user_id,))
    return cursor.fetchall()
