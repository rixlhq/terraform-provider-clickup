resource "clickup_folder_view" "delivery_board" {
  folder_id = clickup_folder.engineering.folder_id
  name      = "Delivery Board"
  type      = "board"

  columns = {
    fields = [
      { field = "name" },
      { field = "status" },
      { field = "assignee" },
    ]
  }

  divide = {
    collapsed = []
  }

  filters = {
    fields      = []
    op          = "AND"
    search      = ""
    show_closed = false
  }

  grouping = {
    collapsed = []
    dir       = 1
    field     = "status"
    ignore    = false
  }

  settings = {
    me_checklists             = false
    me_comments               = false
    me_subtasks               = false
    show_assignees            = true
    show_closed_subtasks      = false
    show_images               = true
    show_subtask_parent_names = false
    show_subtasks             = 1
    show_task_locations       = true
  }

  sorting = {
    fields = [
      { field = "dueDate", dir = 1 },
    ]
  }

  team_sidebar = {
    assigned_comments = true
    assignees         = []
    unassigned_tasks  = true
  }
}
