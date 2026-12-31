import { ContactCsvColumn } from '../generated/site-orval/models.ts'

// The column choices of the CSV export of Contacts, grouped as the export modal shows them: every
// member of the contract's ContactCsvColumn, each in one group.
export const csvExportGroups: {
  name: 'keys' | 'attributes' | 'fields' | 'sources' | 'channels'
  columns: ContactCsvColumn[]
}[] = [
  {
    name: 'keys',
    columns: [ContactCsvColumn.email, ContactCsvColumn.phone, ContactCsvColumn.subjectId],
  },
  {
    name: 'attributes',
    columns: [
      ContactCsvColumn.firstName,
      ContactCsvColumn.lastName,
      ContactCsvColumn.timeZone,
      ContactCsvColumn.country,
      ContactCsvColumn.locale,
      ContactCsvColumn.birthday,
      ContactCsvColumn.city,
      ContactCsvColumn.avatar,
      ContactCsvColumn.createdVia,
      ContactCsvColumn.createdAt,
      ContactCsvColumn.updatedAt,
    ],
  },
  {
    name: 'fields',
    columns: [ContactCsvColumn.customFields, ContactCsvColumn.tags],
  },
  {
    name: 'sources',
    columns: [ContactCsvColumn.firstSource, ContactCsvColumn.lastSource],
  },
  {
    name: 'channels',
    columns: [
      ContactCsvColumn.emailChannel,
      ContactCsvColumn.smsChannel,
      ContactCsvColumn.telegramChannel,
      ContactCsvColumn.whatsappChannel,
    ],
  },
]

// Every column, in the order the modal shows them: what an export holds unless the Member
// unticks some.
export const everyCsvColumn: ContactCsvColumn[] = csvExportGroups.flatMap((group) => group.columns)
