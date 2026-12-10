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
 * A Tracking domain of the Workspace (ADR 0071): a host of its own on which the links of its mail and the first-party tracker are served
*/
class TrackingDomainResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TrackingDomainResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TrackingDomainResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TrackingDomainResource {
        return new TrackingDomainResource();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'host' => fn(ParseNode $n) => $o->setHost($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'lastCheckedAt' => fn(ParseNode $n) => $o->setLastCheckedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'ownershipRecord' => fn(ParseNode $n) => $o->setOwnershipRecord($n->getObjectValue([DnsRecord::class, 'createFromDiscriminatorValue'])),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getEnumValue(TrackingReason::class)),
            'record' => fn(ParseNode $n) => $o->setRecord($n->getObjectValue([CnameRecord::class, 'createFromDiscriminatorValue'])),
            'role' => fn(ParseNode $n) => $o->setRole($n->getEnumValue(TrackingDomainRole::class)),
            'servedAt' => fn(ParseNode $n) => $o->setServedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(TrackingState::class)),
            'stateChangedAt' => fn(ParseNode $n) => $o->setStateChangedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the host property value. The host, lower case with IDN as punycode, e.g. "t.example.com"
     * @return string|null
    */
    public function getHost(): ?string {
        $val = $this->getBackingStore()->get('host');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'host'");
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
     * Gets the lastCheckedAt property value. When the host was most recently checked (null = never)
     * @return Timestamp|null
    */
    public function getLastCheckedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('lastCheckedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastCheckedAt'");
    }

    /**
     * Gets the ownershipRecord property value. The TXT record to publish beside the CNAME, which shows the host is this Workspace's: everycheck needs both (ADR 0173)
     * @return DnsRecord|null
    */
    public function getOwnershipRecord(): ?DnsRecord {
        $val = $this->getBackingStore()->get('ownershipRecord');
        if (is_null($val) || $val instanceof DnsRecord) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ownershipRecord'");
    }

    /**
     * Gets the reason property value. Why the host is not advancing; absent when nothing holds it back
     * @return TrackingReason|null
    */
    public function getReason(): ?TrackingReason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof TrackingReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the record property value. The CNAME to publish
     * @return CnameRecord|null
    */
    public function getRecord(): ?CnameRecord {
        $val = $this->getBackingStore()->get('record');
        if (is_null($val) || $val instanceof CnameRecord) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'record'");
    }

    /**
     * Gets the role property value. What the host does for the Workspace
     * @return TrackingDomainRole|null
    */
    public function getRole(): ?TrackingDomainRole {
        $val = $this->getBackingStore()->get('role');
        if (is_null($val) || $val instanceof TrackingDomainRole) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'role'");
    }

    /**
     * Gets the servedAt property value. When the host first served (null = never): only a host that served is retired rather than deleted
     * @return Timestamp|null
    */
    public function getServedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('servedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'servedAt'");
    }

    /**
     * Gets the state property value. Where the host's verification stands
     * @return TrackingState|null
    */
    public function getState(): ?TrackingState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof TrackingState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Gets the stateChangedAt property value. When the state most recently changed (null = never)
     * @return Timestamp|null
    */
    public function getStateChangedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('stateChangedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stateChangedAt'");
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
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('host', $this->getHost());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('lastCheckedAt', $this->getLastCheckedAt());
        $writer->writeObjectValue('ownershipRecord', $this->getOwnershipRecord());
        $writer->writeEnumValue('reason', $this->getReason());
        $writer->writeObjectValue('record', $this->getRecord());
        $writer->writeEnumValue('role', $this->getRole());
        $writer->writeObjectValue('servedAt', $this->getServedAt());
        $writer->writeEnumValue('state', $this->getState());
        $writer->writeObjectValue('stateChangedAt', $this->getStateChangedAt());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the host property value. The host, lower case with IDN as punycode, e.g. "t.example.com"
     * @param string|null $value Value to set for the host property.
    */
    public function setHost(?string $value): void {
        $this->getBackingStore()->set('host', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the lastCheckedAt property value. When the host was most recently checked (null = never)
     * @param Timestamp|null $value Value to set for the lastCheckedAt property.
    */
    public function setLastCheckedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('lastCheckedAt', $value);
    }

    /**
     * Sets the ownershipRecord property value. The TXT record to publish beside the CNAME, which shows the host is this Workspace's: everycheck needs both (ADR 0173)
     * @param DnsRecord|null $value Value to set for the ownershipRecord property.
    */
    public function setOwnershipRecord(?DnsRecord $value): void {
        $this->getBackingStore()->set('ownershipRecord', $value);
    }

    /**
     * Sets the reason property value. Why the host is not advancing; absent when nothing holds it back
     * @param TrackingReason|null $value Value to set for the reason property.
    */
    public function setReason(?TrackingReason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the record property value. The CNAME to publish
     * @param CnameRecord|null $value Value to set for the record property.
    */
    public function setRecord(?CnameRecord $value): void {
        $this->getBackingStore()->set('record', $value);
    }

    /**
     * Sets the role property value. What the host does for the Workspace
     * @param TrackingDomainRole|null $value Value to set for the role property.
    */
    public function setRole(?TrackingDomainRole $value): void {
        $this->getBackingStore()->set('role', $value);
    }

    /**
     * Sets the servedAt property value. When the host first served (null = never): only a host that served is retired rather than deleted
     * @param Timestamp|null $value Value to set for the servedAt property.
    */
    public function setServedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('servedAt', $value);
    }

    /**
     * Sets the state property value. Where the host's verification stands
     * @param TrackingState|null $value Value to set for the state property.
    */
    public function setState(?TrackingState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

    /**
     * Sets the stateChangedAt property value. When the state most recently changed (null = never)
     * @param Timestamp|null $value Value to set for the stateChangedAt property.
    */
    public function setStateChangedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('stateChangedAt', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
