<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One armed use of a segment (ADR 0316): the version it pinned stays its audience until the use is disarmed or adopts a newer one
*/
class SegmentUse implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SegmentUse and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SegmentUse
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SegmentUse {
        return new SegmentUse();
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
     * Gets the channel property value. The channel of a broadcast; null for an automation and an on-site form
     * @return BroadcastChannel|null
    */
    public function getChannel(): ?BroadcastChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof BroadcastChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(BroadcastChannel::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(UsedByKind::class)),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'segmentVersion' => fn(ParseNode $n) => $o->setSegmentVersion($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the id property value. The id of the broadcast, automation or on-site form, by its kind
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
     * Gets the kind property value. What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
     * @return UsedByKind|null
    */
    public function getKind(): ?UsedByKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof UsedByKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the name property value. The name of the broadcast, automation or on-site form
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the segmentVersion property value. The number of the segment version the use pinned
     * @return int|null
    */
    public function getSegmentVersion(): ?int {
        $val = $this->getBackingStore()->get('segmentVersion');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentVersion'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('segmentVersion', $this->getSegmentVersion());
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
     * Sets the channel property value. The channel of a broadcast; null for an automation and an on-site form
     * @param BroadcastChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?BroadcastChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the id property value. The id of the broadcast, automation or on-site form, by its kind
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
     * @param UsedByKind|null $value Value to set for the kind property.
    */
    public function setKind(?UsedByKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the name property value. The name of the broadcast, automation or on-site form
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the segmentVersion property value. The number of the segment version the use pinned
     * @param int|null $value Value to set for the segmentVersion property.
    */
    public function setSegmentVersion(?int $value): void {
        $this->getBackingStore()->set('segmentVersion', $value);
    }

}
