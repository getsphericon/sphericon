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
 * A test of the Contact's Channel state on one Channel (ADR 0213), read live as a Broadcast meetsit: is holds where the state is one of `states`, isNot where it is none of them, so a test and itsnegation split every Contact. A Contact without a Destination on the Channel is `none`; on Telegrama Contact reads as its chat that fares best. A phone that can be texted is `sms is may_receive`, aTelegram chat bound `telegram isNot none`.
*/
class ChannelStateLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ChannelStateLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ChannelStateLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ChannelStateLeaf {
        return new ChannelStateLeaf();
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
     * Gets the channel property value. The Channel whose state is tested
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ChannelStateLeaf_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(ChannelStateOperator::class)),
            'states' => fn(ParseNode $n) => $o->setStates($n->getCollectionOfEnumValues(ChannelState::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return ChannelStateLeaf_kind|null
    */
    public function getKind(): ?ChannelStateLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ChannelStateLeaf_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. Whether the state is one of the states, or none of them
     * @return ChannelStateOperator|null
    */
    public function getOperator(): ?ChannelStateOperator {
        $val = $this->getBackingStore()->get('operator');
        if (is_null($val) || $val instanceof ChannelStateOperator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operator'");
    }

    /**
     * Gets the states property value. The states compared with
     * @return array<ChannelState>|null
    */
    public function getStates(): ?array {
        $val = $this->getBackingStore()->get('states');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ChannelState::class);
            /** @var array<ChannelState>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'states'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
        $writer->writeCollectionOfEnumValues('states', $this->getStates());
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
     * Sets the channel property value. The Channel whose state is tested
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ChannelStateLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ChannelStateLeaf_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. Whether the state is one of the states, or none of them
     * @param ChannelStateOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?ChannelStateOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

    /**
     * Sets the states property value. The states compared with
     * @param array<ChannelState>|null $value Value to set for the states property.
    */
    public function setStates(?array $value): void {
        $this->getBackingStore()->set('states', $value);
    }

}
