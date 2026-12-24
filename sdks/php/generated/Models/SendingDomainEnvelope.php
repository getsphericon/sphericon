<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The envelope one email Integration of the Workspace sends the Sending domain's mail with(ADR 0184), read with the domain's checks. Set a custom MAIL FROM at the Provider.
*/
class SendingDomainEnvelope implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingDomainEnvelope and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingDomainEnvelope
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingDomainEnvelope {
        return new SendingDomainEnvelope();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the checkedAt property value. When the envelope was last read; null for an externally managed envelope and before the first read
     * @return Timestamp|null
    */
    public function getCheckedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('checkedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'checkedAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'checkedAt' => fn(ParseNode $n) => $o->setCheckedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getStringValue()),
            'integrationName' => fn(ParseNode $n) => $o->setIntegrationName($n->getStringValue()),
            'mailFrom' => fn(ParseNode $n) => $o->setMailFrom($n->getObjectValue([SendingDomainMailFrom::class, 'createFromDiscriminatorValue'])),
            'permissionNeeded' => fn(ParseNode $n) => $o->setPermissionNeeded($n->getObjectValue([SendingDomainEnvelope_permissionNeeded::class, 'createFromDiscriminatorValue'])),
            'provider' => fn(ParseNode $n) => $o->setProvider($n->getStringValue()),
            'records' => fn(ParseNode $n) => $o->setRecords($n->getCollectionOfObjectValues([MailFromRecord::class, 'createFromDiscriminatorValue'])),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(SendingDomainEnvelopeState::class)),
        ];
    }

    /**
     * Gets the integrationId property value. The email Integration
     * @return string|null
    */
    public function getIntegrationId(): ?string {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the integrationName property value. The Integration's name
     * @return string|null
    */
    public function getIntegrationName(): ?string {
        $val = $this->getBackingStore()->get('integrationName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationName'");
    }

    /**
     * Gets the mailFrom property value. The custom MAIL FROM; null unless `state` is `custom`
     * @return SendingDomainMailFrom|null
    */
    public function getMailFrom(): ?SendingDomainMailFrom {
        $val = $this->getBackingStore()->get('mailFrom');
        if (is_null($val) || $val instanceof SendingDomainMailFrom) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'mailFrom'");
    }

    /**
     * Gets the permissionNeeded property value. The permission the Integration's credentials need to read the Provider's configuration; null unless `state` is `unknown`
     * @return SendingDomainEnvelope_permissionNeeded|null
    */
    public function getPermissionNeeded(): ?SendingDomainEnvelope_permissionNeeded {
        $val = $this->getBackingStore()->get('permissionNeeded');
        if (is_null($val) || $val instanceof SendingDomainEnvelope_permissionNeeded) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'permissionNeeded'");
    }

    /**
     * Gets the provider property value. The id of its account's Provider
     * @return string|null
    */
    public function getProvider(): ?string {
        $val = $this->getBackingStore()->get('provider');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provider'");
    }

    /**
     * Gets the records property value. Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check, when the envelope is unknown or managed externally, or when the Provider recommends none
     * @return array<MailFromRecord>|null
    */
    public function getRecords(): ?array {
        $val = $this->getBackingStore()->get('records');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, MailFromRecord::class);
            /** @var array<MailFromRecord>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'records'");
    }

    /**
     * Gets the state property value. Where the envelope is set
     * @return SendingDomainEnvelopeState|null
    */
    public function getState(): ?SendingDomainEnvelopeState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof SendingDomainEnvelopeState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('checkedAt', $this->getCheckedAt());
        $writer->writeStringValue('integrationId', $this->getIntegrationId());
        $writer->writeStringValue('integrationName', $this->getIntegrationName());
        $writer->writeObjectValue('mailFrom', $this->getMailFrom());
        $writer->writeObjectValue('permissionNeeded', $this->getPermissionNeeded());
        $writer->writeStringValue('provider', $this->getProvider());
        $writer->writeCollectionOfObjectValues('records', $this->getRecords());
        $writer->writeEnumValue('state', $this->getState());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the checkedAt property value. When the envelope was last read; null for an externally managed envelope and before the first read
     * @param Timestamp|null $value Value to set for the checkedAt property.
    */
    public function setCheckedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('checkedAt', $value);
    }

    /**
     * Sets the integrationId property value. The email Integration
     * @param string|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?string $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the integrationName property value. The Integration's name
     * @param string|null $value Value to set for the integrationName property.
    */
    public function setIntegrationName(?string $value): void {
        $this->getBackingStore()->set('integrationName', $value);
    }

    /**
     * Sets the mailFrom property value. The custom MAIL FROM; null unless `state` is `custom`
     * @param SendingDomainMailFrom|null $value Value to set for the mailFrom property.
    */
    public function setMailFrom(?SendingDomainMailFrom $value): void {
        $this->getBackingStore()->set('mailFrom', $value);
    }

    /**
     * Sets the permissionNeeded property value. The permission the Integration's credentials need to read the Provider's configuration; null unless `state` is `unknown`
     * @param SendingDomainEnvelope_permissionNeeded|null $value Value to set for the permissionNeeded property.
    */
    public function setPermissionNeeded(?SendingDomainEnvelope_permissionNeeded $value): void {
        $this->getBackingStore()->set('permissionNeeded', $value);
    }

    /**
     * Sets the provider property value. The id of its account's Provider
     * @param string|null $value Value to set for the provider property.
    */
    public function setProvider(?string $value): void {
        $this->getBackingStore()->set('provider', $value);
    }

    /**
     * Sets the records property value. Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check, when the envelope is unknown or managed externally, or when the Provider recommends none
     * @param array<MailFromRecord>|null $value Value to set for the records property.
    */
    public function setRecords(?array $value): void {
        $this->getBackingStore()->set('records', $value);
    }

    /**
     * Sets the state property value. Where the envelope is set
     * @param SendingDomainEnvelopeState|null $value Value to set for the state property.
    */
    public function setState(?SendingDomainEnvelopeState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

}
