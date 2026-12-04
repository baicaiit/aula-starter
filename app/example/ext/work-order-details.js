import attachments from '/admin/assets/system/ext/attachments.js'

export default function workOrderDetails(runtime) {
  const { createElement: h } = runtime.React
  const { useAdminDrawer, useAdminDrawerChrome } = runtime.admin
  const { LumiAlert, LumiDescriptionList, LumiLoading, LumiStack, useUiText } = runtime.ui
  const { useOne } = runtime.lumi
  const Attachments = attachments(runtime)

  return function WorkOrderDetails() {
    const { recordId: id } = useAdminDrawer()
    const { t } = useUiText()
    const title = t('example.page.work_orders.show.title', 'Work order details')
    useAdminDrawerChrome({ title, revision: title })
    const query = useOne({ resource: 'work-orders', id })
    if (id && query.isPending) return h(LumiLoading)
    const record = query.data?.data
    if (!id || query.error || !record) return h(LumiAlert, { tone: 'danger', title: t('example.page.work_orders.unavailable', 'Could not load the work order') })

    return h(LumiStack, { gap: 'lg' },
      h(LumiDescriptionList, { items: [
        { label: t('example.field.title', 'Title'), value: record.title, span: 'full' },
        { label: t('example.field.description', 'Description'), value: record.description || null, span: 'full' },
        { label: t('example.field.department_id', 'Department ID'), value: record.department_id },
        { label: t('example.field.owner_id', 'Owner ID'), value: record.owner_id },
      ] }),
      h(Attachments, { key: id, resource: 'example.work_order', id, readonly: !record.writable }),
    )
  }
}
