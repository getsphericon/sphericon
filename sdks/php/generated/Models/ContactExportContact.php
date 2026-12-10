<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The contact itself
*/
class ContactExportContact implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportContact and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportContact
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportContact {
        return new ContactExportContact();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the avatar property value. https URL of the contact's photo
     * @return ContactExportContact_avatar|null
    */
    public function getAvatar(): ?ContactExportContact_avatar {
        $val = $this->getBackingStore()->get('avatar');
        if (is_null($val) || $val instanceof ContactExportContact_avatar) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'avatar'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the birthday property value. Date of birth
     * @return ContactExportContact_birthday|null
    */
    public function getBirthday(): ?ContactExportContact_birthday {
        $val = $this->getBackingStore()->get('birthday');
        if (is_null($val) || $val instanceof ContactExportContact_birthday) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthday'");
    }

    /**
     * Gets the city property value. City
     * @return ContactExportContact_city|null
    */
    public function getCity(): ?ContactExportContact_city {
        $val = $this->getBackingStore()->get('city');
        if (is_null($val) || $val instanceof ContactExportContact_city) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'city'");
    }

    /**
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return ContactExportContact_country|null
    */
    public function getCountry(): ?ContactExportContact_country {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || $val instanceof ContactExportContact_country) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the customFields property value. Typed custom field values keyed by the field's machine key
     * @return JsonObject|null
    */
    public function getCustomFields(): ?JsonObject {
        $val = $this->getBackingStore()->get('customFields');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFields'");
    }

    /**
     * Gets the email property value. Email address
     * @return ContactExportContact_email|null
    */
    public function getEmail(): ?ContactExportContact_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof ContactExportContact_email) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'avatar' => fn(ParseNode $n) => $o->setAvatar($n->getObjectValue([ContactExportContact_avatar::class, 'createFromDiscriminatorValue'])),
            'birthday' => fn(ParseNode $n) => $o->setBirthday($n->getObjectValue([ContactExportContact_birthday::class, 'createFromDiscriminatorValue'])),
            'city' => fn(ParseNode $n) => $o->setCity($n->getObjectValue([ContactExportContact_city::class, 'createFromDiscriminatorValue'])),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getObjectValue([ContactExportContact_country::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'customFields' => fn(ParseNode $n) => $o->setCustomFields($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([ContactExportContact_email::class, 'createFromDiscriminatorValue'])),
            'firstName' => fn(ParseNode $n) => $o->setFirstName($n->getObjectValue([ContactExportContact_firstName::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'lastName' => fn(ParseNode $n) => $o->setLastName($n->getObjectValue([ContactExportContact_lastName::class, 'createFromDiscriminatorValue'])),
            'locale' => fn(ParseNode $n) => $o->setLocale($n->getObjectValue([ContactExportContact_locale::class, 'createFromDiscriminatorValue'])),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([ContactExportContact_phone::class, 'createFromDiscriminatorValue'])),
            'source' => fn(ParseNode $n) => $o->setSource($n->getEnumValue(ContactExportSource::class)),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getObjectValue([ContactExportContact_subjectId::class, 'createFromDiscriminatorValue'])),
            'timeZone' => fn(ParseNode $n) => $o->setTimeZone($n->getObjectValue([ContactExportContact_timeZone::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the firstName property value. Given name
     * @return ContactExportContact_firstName|null
    */
    public function getFirstName(): ?ContactExportContact_firstName {
        $val = $this->getBackingStore()->get('firstName');
        if (is_null($val) || $val instanceof ContactExportContact_firstName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstName'");
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the lastName property value. Family name
     * @return ContactExportContact_lastName|null
    */
    public function getLastName(): ?ContactExportContact_lastName {
        $val = $this->getBackingStore()->get('lastName');
        if (is_null($val) || $val instanceof ContactExportContact_lastName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastName'");
    }

    /**
     * Gets the locale property value. BCP 47 language tag
     * @return ContactExportContact_locale|null
    */
    public function getLocale(): ?ContactExportContact_locale {
        $val = $this->getBackingStore()->get('locale');
        if (is_null($val) || $val instanceof ContactExportContact_locale) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'locale'");
    }

    /**
     * Gets the phone property value. Phone number
     * @return ContactExportContact_phone|null
    */
    public function getPhone(): ?ContactExportContact_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof ContactExportContact_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the source property value. The door the contact came through
     * @return ContactExportSource|null
    */
    public function getSource(): ?ContactExportSource {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof ContactExportSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the subjectId property value. Canonical subject identifier
     * @return ContactExportContact_subjectId|null
    */
    public function getSubjectId(): ?ContactExportContact_subjectId {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || $val instanceof ContactExportContact_subjectId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Gets the timeZone property value. IANA time zone identifier
     * @return ContactExportContact_timeZone|null
    */
    public function getTimeZone(): ?ContactExportContact_timeZone {
        $val = $this->getBackingStore()->get('timeZone');
        if (is_null($val) || $val instanceof ContactExportContact_timeZone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeZone'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('avatar', $this->getAvatar());
        $writer->writeObjectValue('birthday', $this->getBirthday());
        $writer->writeObjectValue('city', $this->getCity());
        $writer->writeObjectValue('country', $this->getCountry());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('customFields', $this->getCustomFields());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('firstName', $this->getFirstName());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('lastName', $this->getLastName());
        $writer->writeObjectValue('locale', $this->getLocale());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeEnumValue('source', $this->getSource());
        $writer->writeObjectValue('subjectId', $this->getSubjectId());
        $writer->writeObjectValue('timeZone', $this->getTimeZone());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the avatar property value. https URL of the contact's photo
     * @param ContactExportContact_avatar|null $value Value to set for the avatar property.
    */
    public function setAvatar(?ContactExportContact_avatar $value): void {
        $this->getBackingStore()->set('avatar', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the birthday property value. Date of birth
     * @param ContactExportContact_birthday|null $value Value to set for the birthday property.
    */
    public function setBirthday(?ContactExportContact_birthday $value): void {
        $this->getBackingStore()->set('birthday', $value);
    }

    /**
     * Sets the city property value. City
     * @param ContactExportContact_city|null $value Value to set for the city property.
    */
    public function setCity(?ContactExportContact_city $value): void {
        $this->getBackingStore()->set('city', $value);
    }

    /**
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param ContactExportContact_country|null $value Value to set for the country property.
    */
    public function setCountry(?ContactExportContact_country $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the customFields property value. Typed custom field values keyed by the field's machine key
     * @param JsonObject|null $value Value to set for the customFields property.
    */
    public function setCustomFields(?JsonObject $value): void {
        $this->getBackingStore()->set('customFields', $value);
    }

    /**
     * Sets the email property value. Email address
     * @param ContactExportContact_email|null $value Value to set for the email property.
    */
    public function setEmail(?ContactExportContact_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the firstName property value. Given name
     * @param ContactExportContact_firstName|null $value Value to set for the firstName property.
    */
    public function setFirstName(?ContactExportContact_firstName $value): void {
        $this->getBackingStore()->set('firstName', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the lastName property value. Family name
     * @param ContactExportContact_lastName|null $value Value to set for the lastName property.
    */
    public function setLastName(?ContactExportContact_lastName $value): void {
        $this->getBackingStore()->set('lastName', $value);
    }

    /**
     * Sets the locale property value. BCP 47 language tag
     * @param ContactExportContact_locale|null $value Value to set for the locale property.
    */
    public function setLocale(?ContactExportContact_locale $value): void {
        $this->getBackingStore()->set('locale', $value);
    }

    /**
     * Sets the phone property value. Phone number
     * @param ContactExportContact_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?ContactExportContact_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the source property value. The door the contact came through
     * @param ContactExportSource|null $value Value to set for the source property.
    */
    public function setSource(?ContactExportSource $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param ContactExportContact_subjectId|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?ContactExportContact_subjectId $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param ContactExportContact_timeZone|null $value Value to set for the timeZone property.
    */
    public function setTimeZone(?ContactExportContact_timeZone $value): void {
        $this->getBackingStore()->set('timeZone', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
